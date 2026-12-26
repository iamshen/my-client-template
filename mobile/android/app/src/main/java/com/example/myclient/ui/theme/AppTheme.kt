package com.example.myclient.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

class AppPalette(dark: Boolean) {
    private fun tone(v: Int) = Color(v, v, v)
    val background = tone(if (dark) 20 else 255)
    val surface = tone(if (dark) 29 else 248)
    val muted = tone(if (dark) 41 else 238)
    val hover = tone(if (dark) 56 else 225)
    val border = tone(if (dark) 69 else 209)
    val text = tone(if (dark) 242 else 18)
    val secondary = tone(if (dark) 171 else 91)
    val accent = tone(if (dark) 228 else 31)
    val onAccent = tone(if (dark) 20 else 255)
}

@Composable
fun AppTheme(content: @Composable () -> Unit) {
    val dark = isSystemInDarkTheme()
    val p = AppPalette(dark)
    val base = if (dark) darkColorScheme() else lightColorScheme()
    MaterialTheme(colorScheme = base.copy(
        background = p.background, onBackground = p.text,
        surface = p.surface, onSurface = p.text, surfaceVariant = p.muted,
        onSurfaceVariant = p.secondary, outline = p.border,
        primary = p.accent, onPrimary = p.onAccent
    ), content = content)
}
