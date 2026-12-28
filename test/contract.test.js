const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const {
  AN5_CONTRACT_MAJOR,
  AN5_CONTRACT_VERSION,
  parseContractMajor,
  validateSchemaIr,
} = require('@an5/orm/generator');
const {
  SUPPORTED_CONTRACT_MAJOR,
  assertCompatibleContractVersion,
  setAdapterMetadata,
} = require('@an5/adapters');

const root = path.join(__dirname, '..');
const irPath = path.join(root, 'typescript', 'an5-ir.json');
const tsMetadataJsPath = path.join(root, 'typescript', 'an5Metadata.js');
const tsMetadataDtsPath = path.join(root, 'typescript', 'an5Metadata.d.ts');
const pyMetadataPath = path.join(root, 'python', 'an5_metadata.py');
const ormPkgPath = require.resolve('@an5/orm/package.json');
const irSchemaPath = path.join(path.dirname(ormPkgPath), 'generator', 'an5-ir.schema.json');

const ir = JSON.parse(fs.readFileSync(irPath, 'utf8'));
const irSchema = JSON.parse(fs.readFileSync(irSchemaPath, 'utf8'));
const tsMetadata = require(tsMetadataJsPath);
const tsMetadataDts = fs.readFileSync(tsMetadataDtsPath, 'utf8');
const pyMetadata = fs.readFileSync(pyMetadataPath, 'utf8');

test('an5-ir.json matches @an5/orm an5-ir.schema.json contract and validates cleanly', () => {
  assert.equal(irSchema.type, 'object');
  assert.deepEqual(irSchema.required, ['schemaVersion', 'provider', 'models']);

  const versionPattern = new RegExp(irSchema.properties.schemaVersion.pattern);
  assert.equal(ir.schemaVersion, '1.0.0');
  assert.equal(ir.schemaVersion, AN5_CONTRACT_VERSION);
  assert.match(ir.schemaVersion, versionPattern);
  assert.equal(parseContractMajor(ir.schemaVersion), AN5_CONTRACT_MAJOR);
  assert.ok(
    irSchema.properties.provider.enum.includes(ir.provider),
    `Expected IR provider "${ir.provider}" to be in an5-ir.schema.json provider enum`
  );

  assert.deepEqual(validateSchemaIr(ir), { ok: true, errors: [] });

  const majorMismatch = validateSchemaIr({ ...ir, schemaVersion: '2.0.0' });
  assert.equal(majorMismatch.ok, false);
  assert.ok(majorMismatch.errors.some((e) => e.includes('major 2')));
});

test('TypeScript contractVersion and Python CONTRACT_VERSION match an5-ir.json schemaVersion', () => {
  assert.equal(tsMetadata.contractVersion, ir.schemaVersion);
  assert.ok(
    tsMetadataDts.includes(`export declare const contractVersion = "${ir.schemaVersion}";`),
    `Expected an5Metadata.d.ts to declare contractVersion "${ir.schemaVersion}"`
  );

  const pyVersionMatch = pyMetadata.match(/^CONTRACT_VERSION\s*=\s*"([^"]+)"/m);
  assert.ok(pyVersionMatch, 'Expected CONTRACT_VERSION assignment in python/an5_metadata.py');
  assert.equal(pyVersionMatch[1], ir.schemaVersion);
});

test('assertCompatibleContractVersion and setAdapterMetadata enforce major version compatibility', () => {
  assert.equal(SUPPORTED_CONTRACT_MAJOR, AN5_CONTRACT_MAJOR);

  assert.doesNotThrow(() => assertCompatibleContractVersion(tsMetadata.contractVersion));
  assert.doesNotThrow(() =>
    setAdapterMetadata({
      contractVersion: tsMetadata.contractVersion,
      modelToTable: tsMetadata.modelToTable,
      modelFields: tsMetadata.modelFields,
      relationMap: tsMetadata.relationMap,
    })
  );

  assert.throws(
    () => assertCompatibleContractVersion('2.0.0'),
    /Incompatible AN5 contractVersion "2\.0\.0"/
  );
  assert.throws(
    () => assertCompatibleContractVersion('0.9.0'),
    /Incompatible AN5 contractVersion "0\.9\.0"/
  );
  assert.throws(
    () =>
      setAdapterMetadata({
        ...tsMetadata,
        contractVersion: '2.0.0',
      }),
    /Incompatible AN5 contractVersion "2\.0\.0"/
  );
  assert.throws(
    () => assertCompatibleContractVersion('invalid'),
    /Invalid AN5 contractVersion "invalid"/
  );
  assert.throws(
    () => assertCompatibleContractVersion(123),
    /Invalid AN5 contractVersion/
  );
});
