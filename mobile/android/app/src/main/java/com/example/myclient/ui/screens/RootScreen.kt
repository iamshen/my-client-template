package com.example.myclient.ui.screens

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.selection.toggleable
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import com.example.myclient.i18n.AppL10n
import com.example.myclient.store.AppStore
import com.example.myclient.ui.components.AppHeading

@Composable
fun RootScreen() {
    val store = remember { AppStore() }
    var compact by store.compact
    val copy = AppL10n(LocalConfiguration.current.locales[0].language)
    Surface(Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
        Column(Modifier.safeDrawingPadding().padding(20.dp),
            verticalArrangement = Arrangement.spacedBy(if (compact) 8.dp else 16.dp)) {
            AppHeading(copy.workspace)
            Row(Modifier.fillMaxWidth().heightIn(min = 48.dp)
                .toggleable(compact, role = Role.Switch) { compact = it },
                verticalAlignment = Alignment.CenterVertically) {
                Text(copy.compact, Modifier.weight(1f))
                Switch(checked = compact, onCheckedChange = null)
            }
        }
    }
}
