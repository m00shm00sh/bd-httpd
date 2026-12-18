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
import io.ktor.server.plugins.statuspages.StatusPages
import io.ktor.server.response.*
import io.ktor.server.resources.*
import io.ktor.server.routing.*


internal fun Application.configureRouting(isDev: Boolean) {
    val userService: UserService by dependencies
    val refreshService: RefreshService by dependencies
    val jwtService: JwtService by dependencies
    val chirpService: ChirpService by dependencies
    val rateLimitGeneration: RateLimitGeneration by dependencies

    install(StatusPages) {
        exception<Throwable> { call, cause ->
            call.respondText(text = "500: $cause" , status = HttpStatusCode.InternalServerError)
        }
        exception<NoSuchElementException> { call, cause  ->
            call.respondText("404: $cause", status = HttpStatusCode.NotFound)
        }
        exception<UnsupportedOperationException> { call, cause ->
            call.respondText("403: $cause", status = HttpStatusCode.Forbidden)
        }
        exception<AuthenticationFailure> { call, cause ->
            call.respondText("401: $cause", status = HttpStatusCode.Unauthorized)
        }
        exception<IllegalArgumentException> { call, cause ->
            call.respondText("400: $cause", status = HttpStatusCode.BadRequest)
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
