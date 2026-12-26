import SwiftUI
import UIKit

enum AppPalette {
    private static func tone(_ light: CGFloat, _ dark: CGFloat) -> Color {
        Color(uiColor: UIColor { traits in
            UIColor(white: (traits.userInterfaceStyle == .dark ? dark : light) / 255, alpha: 1)
        })
    }

    static let background = tone(255, 20)
    static let surface = tone(248, 29)
    static let muted = tone(238, 41)
    static let hover = tone(225, 56)
    static let border = tone(209, 69)
    static let text = tone(18, 242)
    static let secondary = tone(91, 171)
    static let accent = tone(31, 228)
    static let onAccent = tone(255, 20)
}
