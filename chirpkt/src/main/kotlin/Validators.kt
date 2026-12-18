import io.ktor.http.HttpStatusCode

internal object Validators {
    private val emailRegex = Regex("^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$")
    private const val maxEmailLength = 254
    private const val maxChirpLength = 140

    fun validateEmail(value: String?) {
        if (value == null || value.length > maxEmailLength || !emailRegex.matches(value)) {
            throw ApiException(HttpStatusCode.BadRequest, "invalid email")
        }
    }

    fun validateNewPassword(value: String?) {
        validatePassword(value)
    }

    fun validateLoginPassword(value: String?) {
        validatePassword(value)
    }

    private fun validatePassword(value: String?) {
        if (value == null || value.isBlank()) {
            throw ApiException(HttpStatusCode.BadRequest, "invalid password")
        }
    }

    fun validateChirpBody(value: String?) {
        if (value == null) {
            throw ApiException(HttpStatusCode.BadRequest, "invalid chirp body")
        }
        if (value.length > maxChirpLength) {
            throw ApiException(HttpStatusCode.BadRequest, "chirp is too long")
        }
    }

    fun validateChirpSort(value: String?) {
        if (value != null && value != "asc" && value != "desc") {
            throw ApiException(HttpStatusCode.BadRequest, "invalid sort")
        }
    }

    fun validateNonBlankEvent(value: String?) {
        if (value == null || value.isBlank()) {
            throw ApiException(HttpStatusCode.BadRequest, "invalid event")
        }
    }
}
