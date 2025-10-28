package org.thomas

import java.time.LocalDateTime
import java.time.format.DateTimeFormatter

class TodoList {

}

class TodoItem(
    var title: String,
    var description: String,
) {
    val createdAt: String = LocalDateTime.now()
        .format(DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss"))

}

fun main() {
    val a = 5;
}