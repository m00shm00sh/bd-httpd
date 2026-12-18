import chirp.ChirpService
import chirp.chirpRoutes
import refresh.RefreshService
import refresh.refreshRoutes
import tokens.JwtService
import user.UserService
import user.userRoutes
import webhook.polkaWebhook

import io.ktor.http.*
import io.ktor.server.application.*
import io.ktor.server.plugins.di.dependencies
import io.ktor.server.plugins.PayloadTooLargeException
import io.ktor.server.plugins.bodylimit.RequestBodyLimit
import io.ktor.server.plugins.statuspages.StatusPages
import io.ktor.server.response.*
import io.ktor.server.resources.*
import io.ktor.server.routing.*
import io.ktor.util.AttributeKey
import org.slf4j.LoggerFactory
import java.util.UUID

private val logger = LoggerFactory.getLogger("Routing")
private val requestIdKey = AttributeKey<String>("RequestId")

private suspend fun respondSafeError(
    call: ApplicationCall,
    status: HttpStatusCode,
    publicMessage: String,
    cause: Throwable,
) {
    val requestId = call.attributes.getOrNull(requestIdKey) ?: UUID.randomUUID().toString()
    if (status.value >= 500) {
        logger.error(
            "request failed request_id={} method={} path={} status={}",
            requestId, call.request.local.method.value, call.request.local.uri, status.value, cause,
        )
    } else {
        logger.warn(
            "request rejected request_id={} method={} path={} status={} error={}",
            requestId, call.request.local.method.value, call.request.local.uri, status.value, cause.toString(),
        )
    }
    call.respondText(publicMessage, status = status)
}

internal fun Application.configureRouting(isDev: Boolean) {
    val userService: UserService by dependencies
    val refreshService: RefreshService by dependencies
    val jwtService: JwtService by dependencies
    val chirpService: ChirpService by dependencies
    val rateLimitGeneration: RateLimitGeneration by dependencies

    install(createApplicationPlugin("RequestId") {
        onCall { call ->
            val requestId = UUID.randomUUID().toString()
            call.attributes.put(requestIdKey, requestId)
            call.response.header("X-Request-ID", requestId)
        }
    })
    install(RequestBodyLimit) {
        bodyLimit { 1_000_000L }
    }
    install(StatusPages) {
        exception<ApiException> { call, cause ->
            respondSafeError(call, cause.status, cause.publicMessage, cause)
        }
        exception<NoSuchElementException> { call, cause ->
            respondSafeError(call, HttpStatusCode.NotFound, "not found", cause)
        }
        exception<UnsupportedOperationException> { call, cause ->
            respondSafeError(call, HttpStatusCode.Forbidden, "forbidden", cause)
        }
        exception<AuthenticationFailure> { call, cause ->
            respondSafeError(call, HttpStatusCode.Unauthorized, "unauthorized", cause)
        }
        exception<IllegalArgumentException> { call, cause ->
            respondSafeError(call, HttpStatusCode.BadRequest, "invalid request", cause)
        }
        exception<PayloadTooLargeException> { call, cause ->
            respondSafeError(call, HttpStatusCode.PayloadTooLarge, "request body too large", cause)
        }
        exception<Throwable> { call, cause ->
            respondSafeError(call, HttpStatusCode.InternalServerError, "internal server error", cause)
        }
        status(HttpStatusCode.TooManyRequests) { call, status ->
            call.respondText("Too many requests", status = status)
        }
    }
    install(Resources)

    routing {
        rateLimitedApi {
            route("api") {
                userRoutes(userService, refreshService, jwtService)
                chirpRoutes(jwtService, chirpService)
                refreshRoutes(refreshService, jwtService)
                polkaWebhook(userService)
                miscApiRoutes()
            }
        }
        miscRoutes(isDev, userService, rateLimitGeneration)
    }
}

internal class AuthenticationFailure(s: String): RuntimeException(s)
