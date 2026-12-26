package com.example.myclient

import com.example.myclient.store.*
import org.junit.Assert.*
import org.junit.Test

class RowKeysTest {
    @Test fun acknowledgementKeepsIdentity() {
        val rows = RowKeys()
        val send = SendKey()
        val pending = rows.resolve(send)
        assertEquals(pending, rows.resolve(send, "42"))
        assertEquals(pending, rows.resolve(entity = "42"))
        assertNotEquals(pending, rows.resolve(entity = "43"))
    }
}
