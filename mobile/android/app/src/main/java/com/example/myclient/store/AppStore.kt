package com.example.myclient.store

import java.util.UUID
import androidx.compose.runtime.mutableStateOf

data class RowKey(val value: UUID)
data class SendKey(val value: UUID = UUID.randomUUID())

class RowKeys {
    private val sends = mutableMapOf<SendKey, RowKey>()
    private val entities = mutableMapOf<String, RowKey>()

    fun resolve(send: SendKey? = null, entity: String? = null): RowKey {
        require(send != null || entity != null)
        val key = send?.let { sends[it] } ?: entity?.let { entities[it] }
            ?: RowKey(send?.value ?: UUID.randomUUID())
        send?.let { sends[it] = key }
        entity?.let { entities[it] = key }
        return key
    }
}

class AppStore {
    val compact = mutableStateOf(false)
    val rows = RowKeys()
}
