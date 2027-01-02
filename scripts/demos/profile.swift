// Writes the two profiles of the Terminal for the demos: the colors of Oopsdex, light and dark, and no technical words in
// the title. Usage: profile <folder> <command>
import AppKit
let a = CommandLine.arguments
func hex(_ h: Int) -> NSColor { NSColor(srgbRed: CGFloat(h >> 16 & 255) / 255, green: CGFloat(h >> 8 & 255) / 255, blue: CGFloat(h & 255) / 255, alpha: 1) }
func pack(_ o: Any) -> Data { try! NSKeyedArchiver.archivedData(withRootObject: o, requiringSecureCoding: false) }
let looks: [String: [String: Int]] = [
  "light": ["Background": 0xffffff, "Text": 0x0f1118, "TextBold": 0x0f1118, "Cursor": 0x0f1118, "Selection": 0xe0e2e8,
    "ANSIBlack": 0x0f1118, "ANSIRed": 0xc42c19, "ANSIGreen": 0x1c7a45, "ANSIYellow": 0x8a6100, "ANSIBlue": 0x2456b8, "ANSIMagenta": 0x8a3fb0, "ANSICyan": 0x0b6e80, "ANSIWhite": 0xeceef3],
  "dark": ["Background": 0x1e212c, "Text": 0xf3f3f5, "TextBold": 0xffffff, "Cursor": 0xf3f3f5, "Selection": 0x353a49,
    "ANSIBlack": 0x0f1118, "ANSIRed": 0xff7a6b, "ANSIGreen": 0x7fd99a, "ANSIYellow": 0xffd166, "ANSIBlue": 0x8ab4ff, "ANSIMagenta": 0xd4b8ff, "ANSICyan": 0x6fd3e0, "ANSIWhite": 0xc9cad1],
]
for (look, colors) in looks {
  var p: [String: Any] = ["name": "Oopsdex " + look, "type": "Window Settings", "ProfileCurrentVersion": 2.07, "columnCount": 92, "rowCount": 34,
    "FontAntialias": true, "FontHeightSpacing": 1.08, "UseBoldFonts": true, "UseBrightBold": false, "CursorBlink": false, "CommandString": a[2], "RunCommandAsShell": true,
    "shellExitAction": 0, "warnOnShellCloseAction": 0, "WindowTitle": "shop"]
  for k in ["ShowActiveProcessInTitle", "ShowActiveProcessArgumentsInTitle", "ShowCommandKeyInTitle", "ShowDimensionsInTitle", "ShowRepresentedURLInTitle", "ShowRepresentedURLPathInTitle",
    "ShowShellCommandInTitle", "ShowTTYNameInTitle", "ShowWindowSettingsNameInTitle", "ShowActiveProcessInTabTitle", "ShowActivityIndicatorInTab"] { p[k] = false }
  p["Font"] = pack(NSFont(name: "SFMono-Regular", size: 13) ?? NSFont(name: "Menlo-Regular", size: 13)!)
  for (k, c) in colors {
    p[k + "Color"] = pack(hex(c))
    if k.hasPrefix("ANSI") { p["ANSIBright" + k.dropFirst(4) + "Color"] = pack(hex(k == "ANSIBlack" ? 0x6b6e7a : c)) }
  }
  try! PropertyListSerialization.data(fromPropertyList: p, format: .xml, options: 0).write(to: URL(fileURLWithPath: a[1] + "/Oopsdex " + look + ".terminal"))
}
