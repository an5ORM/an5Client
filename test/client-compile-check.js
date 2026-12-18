#!/usr/bin/env node
/**
 * Compile-check the generated Java, Kotlin and Swift clients.
 *
 * A generator that emits code nobody compiles is a generator that breaks silently: the
 * artifact still looks plausible, and the failure lands in a consumer's build instead of
 * here. So this compiles each generated client against its runtime, the same way a consumer
 * would.
 *
 * Each language skips when its toolchain is absent, so a workspace with only a JDK can still
 * run the rest of the suite.
 */
const { execFileSync } = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');

const adapters = path.join(__dirname, '..', '..', 'an5Adapters');
const client = path.join(__dirname, '..');
const libDir = process.env.AN5_JAVA_LIB_DIR || path.join(os.tmpdir(), 'an5-java-libs');
const liveOnly = process.argv.includes('--live-only');
const kotlinOnly = process.argv.includes('--kotlin-only');
const javaOnly = process.argv.includes('--java-only');
const runJava = !kotlinOnly;
const runKotlin = !javaOnly;
const requireLive = process.env.REQUIRE_LIVE_DB === '1';
const hasLiveUrls = Boolean(process.env.POSTGRES_DATABASE_URL || process.env.MYSQL_DATABASE_URL || process.env.MSSQL_DATABASE_URL);
const driverUrl = 'https://repo1.maven.org/maven2/org/xerial/sqlite-jdbc/3.46.1.3/sqlite-jdbc-3.46.1.3.jar';
const postgresDriverUrl = 'https://repo1.maven.org/maven2/org/postgresql/postgresql/42.7.5/postgresql-42.7.5.jar';
const mysqlDriverUrl = 'https://repo1.maven.org/maven2/com/mysql/mysql-connector-j/9.2.0/mysql-connector-j-9.2.0.jar';
const mssqlDriverUrl = 'https://repo1.maven.org/maven2/com/microsoft/sqlserver/mssql-jdbc/12.8.1.jre11/mssql-jdbc-12.8.1.jre11.jar';
const mavenMirrors = [
  'https://maven-central.storage-download.googleapis.com/maven2',
  'https://repo1.maven.org/maven2',
  'https://repo.maven.apache.org/maven2',
];

function resolveJdbcJar(url, required) {
  fs.mkdirSync(libDir, { recursive: true });
  const match = /^https?:\/\/[^/]+\/maven2\/(.+)$/.exec(url);
  const artifactPath = match ? match[1] : url.replace(/^\/+/, '');
  const jarName = path.basename(artifactPath);
  const jarPath = path.join(libDir, jarName);
  if (fs.existsSync(jarPath) && fs.statSync(jarPath).size > 0) return jarPath;

  let lastErr = null;
  for (const base of mavenMirrors) {
    const mirrorUrl = `${base}/${artifactPath}`;
    const tmpJar = `${jarPath}.tmp-${process.pid}`;
    try {
      console.log(`client-compile-check: fetching ${jarName} from ${new URL(base).hostname}`);
      execFileSync('curl', ['-fsSL', '--retry', '2', '--retry-all-errors', '-o', tmpJar, mirrorUrl], {
        stdio: 'inherit',
      });
      if (!fs.existsSync(tmpJar) || fs.statSync(tmpJar).size === 0) {
        throw new Error(`Downloaded empty file for ${jarName}`);
      }
      fs.renameSync(tmpJar, jarPath);
      return jarPath;
    } catch (err) {
      lastErr = err;
      try {
        fs.rmSync(tmpJar, { force: true });
      } catch {}
    }
  }

  if (required) {
    throw lastErr || new Error(`Failed to fetch ${jarName}`);
  }
  console.log(`client-compile-check: ${jarName} unavailable, skipping runtime test`);
  return null;
}

function resolveSqliteJdbc() {
  return resolveJdbcJar(driverUrl, false);
}
function sources(dir, extension) {
  if (!fs.existsSync(dir)) return [];
  return fs
    .readdirSync(dir, { withFileTypes: true })
    .flatMap((entry) => {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) return sources(full, extension);
      return entry.name.endsWith(extension) ? [full] : [];
    });
}

function javac() {
  if (process.env.JAVA_HOME && fs.existsSync(path.join(process.env.JAVA_HOME, 'bin', 'javac'))) {
    return path.join(process.env.JAVA_HOME, 'bin', 'javac');
  }
  try {
    execFileSync('javac', ['-version'], { stdio: 'ignore' });
    return 'javac';
  } catch {
    return null;
  }
}

function kotlinc() {
  for (const candidate of [
    process.env.KOTLIN_HOME && path.join(process.env.KOTLIN_HOME, 'bin', 'kotlinc'),
    'kotlinc',
  ].filter(Boolean)) {
    try {
      execFileSync(candidate, ['-version'], { stdio: 'ignore' });
      return candidate.includes(path.sep) ? candidate : execFileSync('which', [candidate], { encoding: 'utf8' }).trim();
    } catch {
      // try the next candidate
    }
  }
  return null;
}

function gradle() {
  for (const candidate of [
    process.env.GRADLE_HOME && path.join(process.env.GRADLE_HOME, 'bin', 'gradle'),
    'gradle',
  ].filter(Boolean)) {
    try {
      execFileSync(candidate, ['-version'], { stdio: 'ignore' });
      return candidate;
    } catch {
      // try the next candidate
    }
  }
  return null;
}

function isGradleResolutionFailure(error) {
  const output = `${error.message || ''}${error.stdout || ''}${error.stderr || ''}`;
  return /No cached version|Could not resolve|Could not download|Could not find|Connection (refused|reset|timed out)|UnknownHost|timed? ?out/i.test(
    output
  );
}

function runGradleKotlinCheck(gradleTool, javacTool, workDir, driverJar) {
  const adapterClasses = path.join(workDir, 'adapter-classes');
  fs.mkdirSync(adapterClasses, { recursive: true });
  const adapterList = path.join(workDir, 'adapter-java.txt');
  const adapterJava = sources(path.join(adapters, 'java', 'src', 'main', 'java'), '.java');
  fs.writeFileSync(adapterList, adapterJava.join('\n'), 'utf8');
  execFileSync(javacTool, ['-d', adapterClasses, `@${adapterList}`], { stdio: 'inherit' });

  const projectDir = path.join(workDir, 'kotlin-gradle');
  fs.mkdirSync(projectDir, { recursive: true });
  fs.writeFileSync(path.join(projectDir, 'settings.gradle.kts'), 'rootProject.name = "an5-client-kotlin-check"\n', 'utf8');
  const kotlinAdapterSrc = path.join(adapters, 'kotlin', 'src', 'main', 'kotlin');
  const kotlinClientSrc = path.join(client, 'kotlin');
  const kotlinTestSrc = path.join(client, 'test', 'kotlin');
  const hasRuntimeTest = fs.existsSync(path.join(kotlinTestSrc, 'An5ClientSqliteRuntime.kt'));
  const driverDep = driverJar ? `\n    runtimeOnly(files(${JSON.stringify(driverJar)}))` : '';
  const applicationBlock = hasRuntimeTest
    ? `\napplication {\n    mainClass.set("an5.client.test.An5ClientSqliteRuntime")\n}\n`
    : '';
  const testSrcLine = hasRuntimeTest ? `\n        kotlin.srcDir(${JSON.stringify(kotlinTestSrc)})` : '';
  fs.writeFileSync(
    path.join(projectDir, 'build.gradle.kts'),
    `plugins {
    kotlin("jvm") version "2.4.0"${hasRuntimeTest ? '\n    application' : ''}
}

repositories {
    mavenCentral()
}

dependencies {
    implementation(files(${JSON.stringify(adapterClasses)}))
    implementation(kotlin("stdlib"))${driverDep}
}

java {
    sourceCompatibility = JavaVersion.VERSION_1_8
    targetCompatibility = JavaVersion.VERSION_1_8
}

kotlin {
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_1_8)
    }
}
${applicationBlock}
sourceSets {
    named("main") {
        kotlin.srcDir(${JSON.stringify(kotlinAdapterSrc)})
        kotlin.srcDir(${JSON.stringify(kotlinClientSrc)})${testSrcLine}
    }
}
`,
    'utf8'
  );

  const task = hasRuntimeTest && driverJar ? 'run' : 'compileKotlin';
  const run = (extraArgs) =>
    execFileSync(gradleTool, [...extraArgs, '--no-daemon', '-p', projectDir, task], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    });

  try {
    const out = run(['--offline']);
    if (task === 'run' && out) process.stdout.write(out);
    return true;
  } catch (offlineError) {
    if (!isGradleResolutionFailure(offlineError)) {
      if (offlineError.stdout) process.stdout.write(offlineError.stdout);
      if (offlineError.stderr) process.stderr.write(offlineError.stderr);
      throw offlineError;
    }
    try {
      const out = run([]);
      if (task === 'run' && out) process.stdout.write(out);
      return true;
    } catch (onlineError) {
      if (isGradleResolutionFailure(onlineError)) {
        console.log('client-compile-check: Gradle could not resolve Kotlin dependencies, skipping the Kotlin client');
        return false;
      }
      if (onlineError.stdout) process.stdout.write(onlineError.stdout);
      if (onlineError.stderr) process.stderr.write(onlineError.stderr);
      throw onlineError;
    }
  }
}

function swift() {
  for (const candidate of [
    process.env.SWIFT_HOME && path.join(process.env.SWIFT_HOME, 'usr', 'bin', 'swift'),
    'swift',
  ].filter(Boolean)) {
    try {
      execFileSync(candidate, ['--version'], { stdio: 'ignore' });
      return candidate;
    } catch {
      // try the next candidate
    }
  }
  return null;
}

const work = fs.mkdtempSync(path.join(os.tmpdir(), 'an5-jvm-client-'));
let ran = 0;
try {
  const javacTool = javac();
  if (!javacTool) {
    console.log('client-compile-check: no JDK installed, skipping the JVM clients');
  } else {
    const classes = path.join(work, 'classes');
    fs.mkdirSync(classes, { recursive: true });
    const listFile = path.join(work, 'sources.txt');
    const all = [
      ...sources(path.join(adapters, 'java', 'src', 'main', 'java'), '.java'),
      ...sources(path.join(client, 'java'), '.java'),
    ];
    fs.writeFileSync(listFile, all.join('\n'), 'utf8');
    execFileSync(javacTool, ['-Xlint:all', '-Werror', '-d', classes, `@${listFile}`], { stdio: 'inherit' });
    console.log(`an5Client Java client compiles clean (${all.length} files)`);
    ran++;

    const classpathJars = [];
    let driverJar = null;
    if (!liveOnly) {
      driverJar = resolveSqliteJdbc();
      if (driverJar) {
        classpathJars.push(driverJar);
      }
    }
    if (liveOnly || hasLiveUrls || requireLive) {
      if (process.env.POSTGRES_DATABASE_URL || requireLive) {
        classpathJars.push(resolveJdbcJar(postgresDriverUrl, true));
      }
      if (process.env.MYSQL_DATABASE_URL || requireLive) {
        classpathJars.push(resolveJdbcJar(mysqlDriverUrl, true));
      }
      if (process.env.MSSQL_DATABASE_URL || requireLive) {
        classpathJars.push(resolveJdbcJar(mssqlDriverUrl, true));
      }
    }

    const javaRuntimeTest = path.join(client, 'test', 'java', 'An5ClientSqliteRuntime.java');
    if (runJava) {
      if (classpathJars.length > 0 && fs.existsSync(javaRuntimeTest)) {
        const testClasses = path.join(work, 'java-test-classes');
        fs.mkdirSync(testClasses, { recursive: true });
        const javaBin = javacTool.endsWith('javac') ? javacTool.replace(/javac$/, 'java') : 'java';
        execFileSync(javacTool, ['-cp', classes, '-d', testClasses, javaRuntimeTest], { stdio: 'inherit' });
        execFileSync(
          javaBin,
          [
            '-cp',
            [testClasses, classes, ...classpathJars].join(path.delimiter),
            'An5ClientSqliteRuntime',
            ...(liveOnly ? ['--live-only'] : []),
          ],
          { stdio: 'inherit' }
        );
      } else if (liveOnly) {
        if (requireLive) {
          throw new Error('POSTGRES_DATABASE_URL / MYSQL_DATABASE_URL / MSSQL_DATABASE_URL and JDBC drivers are required when REQUIRE_LIVE_DB=1');
        }
        console.log('client-compile-check: no live database URLs set, skipping Java live DB runtime tests');
      }
    }

    const kotlinTool = runKotlin ? kotlinc() : null;
    if (runKotlin) {
      if (liveOnly && !hasLiveUrls) {
        if (requireLive) {
          throw new Error('POSTGRES_DATABASE_URL / MYSQL_DATABASE_URL / MSSQL_DATABASE_URL are required when REQUIRE_LIVE_DB=1');
        }
        console.log('client-compile-check: no live database URLs set, skipping Kotlin live DB runtime tests');
      } else if (!kotlinTool) {
        const gradleTool = liveOnly ? null : gradle();
        if (!gradleTool) {
          if (liveOnly && requireLive) {
            throw new Error('kotlinc is required for Kotlin live DB runtime tests when REQUIRE_LIVE_DB=1');
          }
          console.log('client-compile-check: neither kotlinc nor gradle installed, skipping the Kotlin client');
        } else if (runGradleKotlinCheck(gradleTool, javacTool, work, driverJar)) {
          console.log('an5Client Kotlin client compiles clean (via Gradle)');
          ran++;
        }
      } else if (classpathJars.length > 0 || !liveOnly) {
        const stdlib = path.join(path.dirname(path.dirname(kotlinTool)), 'lib', 'kotlin-stdlib.jar');
        const kotlinClasses = path.join(work, 'kotlin-classes');
        fs.mkdirSync(kotlinClasses, { recursive: true });
        const kotlinFiles = [
          ...sources(path.join(adapters, 'kotlin', 'src', 'main', 'kotlin'), '.kt'),
          ...sources(path.join(client, 'kotlin'), '.kt'),
          ...sources(path.join(client, 'test', 'kotlin'), '.kt'),
        ];
        execFileSync(
          kotlinTool,
          [
            '-classpath',
            [classes, fs.existsSync(stdlib) ? stdlib : null].filter(Boolean).join(path.delimiter),
            '-d',
            kotlinClasses,
            ...kotlinFiles,
          ],
          { stdio: 'inherit' }
        );
        console.log('an5Client Kotlin client compiles clean');
        ran++;

        if (classpathJars.length > 0 && fs.existsSync(stdlib)) {
          const javaBin = javacTool.endsWith('javac') ? javacTool.replace(/javac$/, 'java') : 'java';
          execFileSync(
            javaBin,
            [
              '-cp',
              [kotlinClasses, classes, stdlib, ...classpathJars].join(path.delimiter),
              'an5.client.test.An5ClientSqliteRuntime',
              ...(liveOnly ? ['--live-only'] : []),
            ],
            { stdio: 'inherit' }
          );
        }
      }
    }
  }

  const swiftTool = liveOnly ? null : swift();
  const hasSQLiteHeaders = ['/usr/include/sqlite3.h', '/usr/local/include/sqlite3.h'].some((h) =>
    fs.existsSync(h)
  );
  if (!swiftTool || !hasSQLiteHeaders) {
    console.log('client-compile-check: no Swift toolchain or SQLite headers, skipping the Swift client');
  } else {
    // The generated manifest is built as written, with only the dependency swapped for a
    // local path: a package referenced by URL resolves to the identity in its last path
    // component, which a checkout on disk does not reproduce. Checking the emitted manifest
    // too is the point — a client that ships without a resolvable manifest is not a client.
    const packageDir = path.join(work, 'An5Client');
    fs.cpSync(path.join(client, 'swift'), packageDir, { recursive: true });
    const manifest = path.join(packageDir, 'Package.swift');
    const adaptersSwift = path.join(adapters, 'swift');
    const runtimeIdentity = path.basename(adaptersSwift);
    fs.writeFileSync(
      manifest,
      fs
        .readFileSync(manifest, 'utf8')
        .replace(/\.package\(url: "[^"]+", from: "[^"]+"\)/, `.package(path: ${JSON.stringify(adaptersSwift)})`)
        .replace(/package: "an5Adapters"/, `package: ${JSON.stringify(runtimeIdentity)}`)
    );
    execFileSync(swiftTool, ['build', '--scratch-path', path.join(work, 'build')], {
      cwd: packageDir,
      stdio: 'inherit',
    });
    console.log('an5Client Swift client compiles clean');

    const swiftRuntimeDir = path.join(client, 'test', 'swift');
    if (fs.existsSync(path.join(swiftRuntimeDir, 'Package.swift'))) {
      const runtimePackageDir = path.join(work, 'An5ClientRuntime');
      fs.cpSync(swiftRuntimeDir, runtimePackageDir, { recursive: true });
      const runtimeManifest = path.join(runtimePackageDir, 'Package.swift');
      fs.writeFileSync(
        runtimeManifest,
        fs
          .readFileSync(runtimeManifest, 'utf8')
          .replace(/\.package\(path: "\.\.\/\.\.\/swift"\)/, '.package(path: "../An5Client")')
          .replace(/\.package\(path: "\.\.\/\.\.\/\.\.\/an5Adapters\/swift"\)/, `.package(path: ${JSON.stringify(adaptersSwift)})`)
          .replace(/package: "swift"/g, (match, offset, full) => {
            const prefix = full.slice(Math.max(0, offset - 40), offset);
            return prefix.includes('An5Client') ? 'package: "An5Client"' : `package: ${JSON.stringify(runtimeIdentity)}`;
          })
      );
      execFileSync(swiftTool, ['test', '--scratch-path', path.join(work, 'build-runtime')], {
        cwd: runtimePackageDir,
        stdio: 'inherit',
      });
      console.log('an5Client Swift SQLite runtime tests passed');
    }
    ran++;
  }
} finally {
  fs.rmSync(work, { recursive: true, force: true });
}

if (ran === 0) {
  console.log('client-compile-check: no toolchain available, nothing was checked');
}