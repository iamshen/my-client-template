package com.example.myclient.i18n

class AppL10n(language: String) {
    val workspace = if (language == "zh") "工作区" else "Workspace"
    val compact = if (language == "zh") "紧凑布局" else "Compact density"
}
