import io.ktor.server.application.*
import io.ktor.server.netty.EngineMain
import io.ktor.server.plugins.di.*

import chirp.ChirpService
import refresh.RefreshService
import tokens.JwtService
import user.UserService

fun main(args: Array<String>) {
    EngineMain.main(args)
}

fun Application.module() {
    val config = AppConfig.config(environment.config.asPropertyMap())
    val db = Database(config.db)

    doModule(db, config)

}

internal fun Application.doModule(db: Database, config: AppConfig.App) {
    val rateLimitGeneration = RateLimitGeneration()
    install(DI)
    dependencies {
        provide<Database> { db }
        provide<RateLimitGeneration> { rateLimitGeneration }
        provide { UserService(resolve()) }
        provide { RefreshService(resolve()) }
        provide { JwtService(config.jwt) }
        provide { ChirpService(resolve()) }
    }
    configureRateLimiting(rateLimitGeneration, config.rateLimit)
    configureSerialization()
    configureSecurity(config.polka)
    configureRouting(config.platform == "dev")

}