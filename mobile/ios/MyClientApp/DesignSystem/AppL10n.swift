import Foundation

struct AppL10n {
    let locale: Locale
    private var chinese: Bool { locale.language.languageCode?.identifier == "zh" }
    var workspace: String { chinese ? "工作区" : "Workspace" }
    var compact: String { chinese ? "紧凑布局" : "Compact density" }
}
