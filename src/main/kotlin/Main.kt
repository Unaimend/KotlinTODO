package org.thomas

import java.net.HttpURLConnection
import java.net.URI
import java.time.LocalDateTime
import java.time.format.DateTimeFormatter

enum class ApiEndpoint(val url: String) {
    SIGN_UP("http://localhost:8080/signup"),
}

class TodoList {

    var username: String? = null
    var password: String? = null
    fun signIn() {

    }

    fun signUp() {
        println("Signing up:")
        println("Please enter your username")
        username = readln();
        println("Please enter your password")
        password = readln();

        val jsonPayload = """{"username": "$username", "password": "$password"}"""

        val url = URI(ApiEndpoint.SIGN_UP.url).toURL()
        with(url.openConnection() as HttpURLConnection) {
            requestMethod = "POST"
            setRequestProperty("Content-Type", "application/json")
            doOutput = true

            outputStream.bufferedWriter().use { it.write(jsonPayload) }

            val response = inputStream.bufferedReader().use { it.readText() }
            println("Response: $response")
        }
    }
}

class TodoItem(
    var title: String,
    var description: String,
) {
    val createdAt: String = LocalDateTime.now()
        .format(DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss"))

}


fun main() {
    var t: TodoList = TodoList()
    var selectedSignOption: Int? = 3
    while(selectedSignOption !in 1..2) {
        println("Do you want to: \n 1) Sign Up? \n 2) Sign In?")
        selectedSignOption = readln().toIntOrNull() ?: 0
    }
    assert(selectedSignOption in 1..2)

    when (selectedSignOption) {
        1 -> t.signUp()
        2 -> t.signIn()
        else -> throw IllegalStateException("Unreachable code reached: $selectedSignOption")
    }


}