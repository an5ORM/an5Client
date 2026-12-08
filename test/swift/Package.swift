// swift-tools-version: 5.9
import PackageDescription

let package = Package(
    name: "An5ClientRuntime",
    dependencies: [
        .package(path: "../../swift"),
        .package(path: "../../../an5Adapters/swift")
    ],
    targets: [
        .testTarget(
            name: "An5ClientRuntimeTests",
            dependencies: [
                .product(name: "An5Client", package: "swift"),
                .product(name: "An5Adapters", package: "swift")
            ]
        )
    ]
)
