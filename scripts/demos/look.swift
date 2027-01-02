// Makes the whole Mac light or dark. Usage: look <light or dark>
import Foundation
typealias Set = @convention(c) (Bool) -> Void
let sky = dlopen("/System/Library/PrivateFrameworks/SkyLight.framework/SkyLight", RTLD_NOW)
guard let set = dlsym(sky, "SLSSetAppearanceThemeLegacy") else { print("LOOK this macOS can't do it"); exit(1) }
unsafeBitCast(set, to: Set.self)(CommandLine.arguments[1] == "dark")
print("LOOK", CommandLine.arguments[1])
