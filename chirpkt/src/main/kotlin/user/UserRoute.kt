package user

import put
import post
import AuthenticationFailure
import Validators
import refresh.RefreshService
import tokens.JwtService

import io.ktor.http.HttpStatusCode
import io.ktor.resources.Resource
import io.ktor.server.auth.authenticate
import io.ktor.server.routing.Route

@Resource("users")
internal class UserRoute

@Resource("login")
internal class LoginRoute

internal fun Route.userRoutes(
    userService: UserService,
    refreshService: RefreshService,
    tokenService: JwtService,
) {

    // create user
    post<UserRoute, UserRequest, UserResponse>(HttpStatusCode.Created) { _, req ->
        Validators.validateEmail(req.email)
        Validators.validateNewPassword(req.password)
        val result = userService.createUser(req.toUserEntry())
        result
    }
    // login user
    post<LoginRoute, UserRequest, UserResponseWithToken> { _, req ->
        Validators.validateEmail(req.email)
        Validators.validateLoginPassword(req.password)
        val (user, userResp) = userService.getUserByEmail(req.email)
            ?: throw AuthenticationFailure("bad login")
        if (!user.password.test(req.password))
            throw AuthenticationFailure("bad login")
        val refreshToken = refreshService.createRefreshTokenForUser(userResp.id!!)
        val accessToken = tokenService.createToken(userResp.id)
        userResp.withTokens(accessToken, refreshToken)
    }
    authenticate("access") {
        // update user
        put<UserRoute, UserRequest, UserResponse> { _, req ->
            Validators.validateEmail(req.email)
            Validators.validateNewPassword(req.password)
            val user = tokenService.getUser(call) ?: throw AuthenticationFailure("")
            val result = userService.updateUser(req.toUserEntry(), user)
                ?: throw NoSuchElementException("no user")
            result.copy(id = user, email = req.email,)
        }
    }

}