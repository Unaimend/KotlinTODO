package org.thomas

import java.net.HttpURLConnection
import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse
import java.time.LocalDateTime
import java.time.format.DateTimeFormatter

fun eprintln(message: Any?) = System.err.println(message)


enum class ApiEndpoint(val url: String) {
    SIGN_UP("http://localhost:8080/signup"),
    INSERT("http://localhost:8080/insert"),
    LIST("http://localhost:8080/list"),
}

class TodoList {

    var username: String? = null
    var password: String? = null
    var currentToken: String? = null
    fun signIn() {
        println("Signing in:")
        println("Please enter your username")
        username = readln();
        println("Please enter your password")
        password = readln();

        val url = "http://localhost:8080/login"

        // Construct the JSON body inline
        val jsonBody = """{"username": "$username", "password": "$password"}"""

        val client = HttpClient.newHttpClient() // Simplified client creation

        val request = HttpRequest.newBuilder()
            .uri(URI.create(url))
            .header("Content-Type", "application/json")
            .POST(HttpRequest.BodyPublishers.ofString(jsonBody))
            .build()

        println("Attempting to log in to $url with Username: $username")

        val response = client.send(request, HttpResponse.BodyHandlers.ofString())
        if (response.statusCode() in 200..299) {
            println("You have been logged in")
            currentToken = response.body();

        } else {
            eprintln("Login failed. Status: ${response.statusCode()}. Response: ${response.body()}")
        }
    }

    fun signUp() {
        println("Signing up:")
        println("Please enter your username")
        username = readln();
        println("Please enter your password")
        password = readln();

        val jsonPayload = """{"username": "$username", "password": "$password"}"""

        val client = HttpClient.newHttpClient()
        val request = HttpRequest.newBuilder()
            .uri(URI.create(ApiEndpoint.SIGN_UP.url))
            .header("Content-Type", "application/json")
            .POST(HttpRequest.BodyPublishers.ofString(jsonPayload))
            .build()

        val response = client.send(request, HttpResponse.BodyHandlers.ofString())
        when (response.statusCode()) {
            200 -> println("User created")
            else -> eprintln("Error during user creation")
        }
    }

    fun insertDataWithAuth(): String? {

        println("Insert title")
        var title = readln();
        println("Insert description")
        var description = readln();

        val jsonBody = """
        {"title": "$title", "description": "$description"}
    """.trimIndent()

        val client = HttpClient.newHttpClient()

        val request = HttpRequest.newBuilder()
            .uri(URI.create(ApiEndpoint.INSERT.url))
            // 1. Set the Content-Type header
            .header("Content-Type", "application/json")
            // 2. Set the Authorization header (the key difference)
            .header("Authorization", "Bearer $currentToken")
            .POST(HttpRequest.BodyPublishers.ofString(jsonBody))
            .build()


        return try {
            val response = client.send(request, HttpResponse.BodyHandlers.ofString())

            if (response.statusCode() in 200..299) {
                println("Inserted note $title")
                response.body()
            } else {
                println("Request failed. Status: ${response.statusCode()}. Response: ${response.body()}")
                null
            }
        } catch (e: Exception) {
            println("Request error: ${e.message}")
            null
        }
    }

    fun listItems() {
        val client = HttpClient.newHttpClient()

        val request = HttpRequest.newBuilder()
            .uri(URI.create(ApiEndpoint.LIST.url))
            // 1. Set the Content-Type header
            .header("Content-Type", "application/json")
            // 2. Set the Authorization header (the key difference)
            .header("Authorization", "Bearer $currentToken")
            .GET()
            .build()

        try {
            val response = client.send(request, HttpResponse.BodyHandlers.ofString())
            if (response.statusCode() in 200..299) {
                println(response.body())
            } else {
                eprintln("Could not list items")
            }
        } catch (e: Exception) {
            println("Request error: ${e.message}")
        }
    }
}

fun main() {
    var t: TodoList = TodoList()
    var selectedSignOption: Int? = 3
    while (selectedSignOption !in 1..2) {
        println("Do you want to: \n 1) Sign Up? \n 2) Sign In?")
        selectedSignOption = readln().toIntOrNull() ?: 0
    }
    assert(selectedSignOption in 1..2)

    when (selectedSignOption) {
        1 -> t.signUp()
        2 -> t.signIn()
        else -> throw IllegalStateException("Unreachable code reached: $selectedSignOption")
    }

    var maybeQuit: Int? = 0
    while (maybeQuit !in 1..2) {
        println("Do you want to: \n 1) Sign In? \n 2) Quit?")
        maybeQuit = readln().toIntOrNull() ?: 0
    }

    when (maybeQuit) {
        1 -> t.signIn()
        2 -> {
            println("Have a nice day!"); System.exit(0)
        }
    }

    var insertNewMessage: Int? = 0
    while (true) {
        println("Do you want to: \n 1) Insert a new message? \n 2) List items \n 3) Quit?")
        insertNewMessage = readln().toIntOrNull() ?: 0
        when (insertNewMessage) {
            1 -> t.insertDataWithAuth()
            2 -> t.listItems()
            3 -> {
                println("Have a nice day!"); System.exit(0)
            }
        }
    }

}