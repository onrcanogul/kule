// Draws kule's icons. Run: swift build/icon/draw.swift <tray.png> <iconset dir>
import AppKit

// tower fills a crenellated tower in a 16x16 design grid, origin at the bottom left.
func tower(windowGap: Bool) -> NSBezierPath {
    let p = NSBezierPath()
    p.windingRule = .evenOdd
    let outline: [(CGFloat, CGFloat)] = [
        (3, 0.5), (13, 0.5), (13, 2.5), (11.5, 2.5), (11, 9), (12.5, 10), (12.5, 15.5),
        (10.5, 15.5), (10.5, 13.5), (9, 13.5), (9, 15.5), (7, 15.5), (7, 13.5), (5.5, 13.5), (5.5, 15.5), (3.5, 15.5),
        (3.5, 10), (5, 9), (4.5, 2.5), (3, 2.5),
    ]
    p.move(to: NSPoint(x: outline[0].0, y: outline[0].1))
    outline.dropFirst().forEach { p.line(to: NSPoint(x: $0.0, y: $0.1)) }
    p.close()
    if windowGap { p.appendRoundedRect(NSRect(x: 7, y: 4.5, width: 2, height: 3.5), xRadius: 1, yRadius: 1) }
    return p
}

func png(_ size: Int, points: CGFloat, _ draw: (CGFloat) -> Void) -> Data {
    let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: size, pixelsHigh: size, bitsPerSample: 8, samplesPerPixel: 4,
                               hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
    NSGraphicsContext.saveGraphicsState()
    NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
    draw(CGFloat(size))
    NSGraphicsContext.restoreGraphicsState()
    rep.size = NSSize(width: points, height: points)
    return rep.representation(using: .png, properties: [:])!
}

func place(_ path: NSBezierPath, side: CGFloat, inset: CGFloat) {
    let t = NSAffineTransform()
    t.translateX(by: inset, yBy: inset)
    t.scale(by: (side - 2 * inset) / 16)
    path.transform(using: t as AffineTransform)
    path.fill()
}

func color(_ hex: Int) -> NSColor {
    NSColor(deviceRed: CGFloat(hex >> 16 & 255) / 255, green: CGFloat(hex >> 8 & 255) / 255, blue: CGFloat(hex & 255) / 255, alpha: 1)
}

let args = CommandLine.arguments
// Menu bar template: black with alpha, 18 pt at 2x.
try png(36, points: 18) { side in
    NSColor.black.setFill()
    place(tower(windowGap: true), side: side, inset: 3)
}.write(to: URL(fileURLWithPath: args[1]))

// Application icon: the design's background and accent, on Apple's icon grid.
for (points, scale) in [(16, 1), (16, 2), (32, 1), (32, 2), (128, 1), (128, 2), (256, 1), (256, 2), (512, 1), (512, 2)] {
    let data = png(points * scale, points: CGFloat(points)) { side in
        let margin = side * 100 / 1024
        color(0x1C1B22).setFill()
        NSBezierPath(roundedRect: NSRect(x: margin, y: margin, width: side - 2 * margin, height: side - 2 * margin),
                     xRadius: side * 185 / 1024, yRadius: side * 185 / 1024).fill()
        color(0xFFB38A).setFill()
        place(tower(windowGap: true), side: side, inset: side * 270 / 1024)
    }
    let suffix = scale == 2 ? "@2x" : ""
    try data.write(to: URL(fileURLWithPath: "\(args[2])/icon_\(points)x\(points)\(suffix).png"))
}
