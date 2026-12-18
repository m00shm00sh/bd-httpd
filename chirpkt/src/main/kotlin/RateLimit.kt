import io.ktor.server.application.Application
import io.ktor.server.application.install
import io.ktor.server.plugins.origin
import io.ktor.server.plugins.ratelimit.RateLimit
import io.ktor.server.plugins.ratelimit.RateLimitName
import io.ktor.server.plugins.ratelimit.rateLimit
import io.ktor.server.routing.Route
import java.util.concurrent.atomic.AtomicLong
import kotlin.time.Duration.Companion.seconds

internal class RateLimitGeneration {
    private val generation = AtomicLong(0)

    fun current(): Long = generation.get()

    fun reset() {
        generation.incrementAndGet()
    }
}

internal fun Application.configureRateLimiting(generation: RateLimitGeneration, config: AppConfig.RateLimit) {
    install(RateLimit) {
        register(RateLimitName("api")) {
            rateLimiter(limit = config.maxRequests, refillPeriod = config.windowSecs.seconds)
            requestKey { call -> "${generation.current()}:${call.request.origin.remoteHost}" }
        }
    }
}

internal fun Route.rateLimitedApi(block: Route.() -> Unit) {
    rateLimit(RateLimitName("api")) {
        block()
    }
}
