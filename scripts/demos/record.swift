// Records the newest window of the Terminal as a video, until a file is there. It records the screen at the place of the
// window: if a program records a window, macOS shows a sign for it in place of the red, yellow and green button.
// Behind the window is a plain one in the color of the page, for the round corners.
// Usage: record <video> <file that ends it> <light or dark>
import AppKit
import AVFoundation
import ScreenCaptureKit
let a = CommandLine.arguments
_ = NSApplication.shared // without it, a program of the terminal has no connection to the screen
setbuf(stdout, nil)
let behind = a[3] == "dark" ? NSColor(srgbRed: 15 / 255, green: 17 / 255, blue: 24 / 255, alpha: 1) : NSColor.white
final class Recorder: NSObject, SCStreamOutput, SCStreamDelegate {
  var writer: AVAssetWriter!, input: AVAssetWriterInput!, first: CMTime?, last: CMSampleBuffer?, frames = 0
  func stream(_ s: SCStream, didOutputSampleBuffer b: CMSampleBuffer, of type: SCStreamOutputType) {
    guard type == .screen, b.isValid, let info = (CMSampleBufferGetSampleAttachmentsArray(b, createIfNecessary: false) as? [[SCStreamFrameInfo: Any]])?.first,
      let raw = info[.status] as? Int, SCFrameStatus(rawValue: raw) == .complete else { return }
    if first == nil { first = b.presentationTimeStamp; writer.startWriting(); writer.startSession(atSourceTime: first!) }
    if input.isReadyForMoreMediaData { input.append(b); frames += 1 }
  }
  func stream(_ s: SCStream, didStopWithError e: Error) { print("STOPPED", e) }
}
let r = Recorder()
NSApp.setActivationPolicy(.accessory)
let plain = NSWindow(contentRect: NSScreen.main!.frame, styleMask: .borderless, backing: .buffered, defer: false)
plain.backgroundColor = behind; plain.level = NSWindow.Level(rawValue: NSWindow.Level.normal.rawValue - 1); plain.orderFrontRegardless()
Task { @MainActor in
  do {
    var windows: [SCWindow] = [], screens: [SCDisplay] = []
    for _ in 0..<40 where windows.isEmpty || !FileManager.default.fileExists(atPath: a[2] + ".ready") {
      try await Task.sleep(nanoseconds: 300_000_000)
      let all = try await SCShareableContent.excludingDesktopWindows(true, onScreenWindowsOnly: true)
      screens = all.displays
      windows = all.windows.filter { $0.owningApplication?.bundleIdentifier == "com.apple.Terminal" && $0.frame.height > 200 && $0.windowLayer == 0 }
    }
    print("windows", windows.map { "\($0.windowID) \($0.title ?? "") \($0.frame)" })
    guard let w = windows.max(by: { $0.windowID < $1.windowID }) else { print("NO WINDOW"); exit(1) }
    let c = SCStreamConfiguration()
    c.width = Int(w.frame.width) * 2; c.height = Int(w.frame.height) * 2; c.minimumFrameInterval = CMTime(value: 1, timescale: 30)
    c.showsCursor = false; c.sourceRect = w.frame; c.captureResolution = .best; c.scalesToFit = false
    c.colorSpaceName = CGColorSpace.sRGB
    guard let screen = screens.first(where: { $0.displayID == CGMainDisplayID() }) else { print("NO SCREEN"); exit(1) }
    NSRunningApplication.runningApplications(withBundleIdentifier: "com.apple.Terminal").first?.activate()
    try await Task.sleep(nanoseconds: 700_000_000)
    print("step configuration", c.width, c.height, screen.frame)
    r.writer = try AVAssetWriter(outputURL: URL(fileURLWithPath: a[1]), fileType: .mp4)
    r.input = AVAssetWriterInput(mediaType: .video, outputSettings: [AVVideoCodecKey: AVVideoCodecType.h264, AVVideoWidthKey: c.width, AVVideoHeightKey: c.height,
      AVVideoCompressionPropertiesKey: [AVVideoAverageBitRateKey: 9_000_000, AVVideoProfileLevelKey: AVVideoProfileLevelH264HighAutoLevel]])
    r.input.expectsMediaDataInRealTime = true; r.writer.add(r.input)
    print("step writer")
    let s = SCStream(filter: SCContentFilter(display: screen, excludingWindows: []), configuration: c, delegate: r)
    try s.addStreamOutput(r, type: .screen, sampleHandlerQueue: DispatchQueue(label: "frames"))
    print("step stream"); try await s.startCapture(); print("step started")
    let begin = Date()
    FileManager.default.createFile(atPath: a[2] + ".go", contents: nil)
    while !FileManager.default.fileExists(atPath: a[2]) && Date().timeIntervalSince(begin) < 60 { try await Task.sleep(nanoseconds: 50_000_000) }
    try await s.stopCapture(); r.input.markAsFinished(); await r.writer.finishWriting()
    print("RECORDED", a[1], c.width, c.height, r.frames, "frames", Date().timeIntervalSince(begin), "seconds", r.writer.status.rawValue, r.writer.error.map { "\($0)" } ?? ""); exit(0)
  } catch { print("ERROR", error); exit(1) }
}
NSApp.run()
