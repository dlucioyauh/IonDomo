package com.ionkod.iondomo.net

import com.ionkod.iondomo.config.SecureConfigManager
import java.net.HttpURLConnection

object DeviceAuth {
    fun apply(conn: HttpURLConnection) {
        val token = try { SecureConfigManager.getDeviceToken() } catch (e: Exception) { null }
        if (!token.isNullOrEmpty()) conn.setRequestProperty("X-Device-Token", token)
    }
}
