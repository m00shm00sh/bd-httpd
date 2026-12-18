import io.ktor.http.HttpStatusCode

internal class ApiException(
    val status: HttpStatusCode,
    val publicMessage: String,
    cause: Throwable? = null,
) : RuntimeException(publicMessage, cause)
