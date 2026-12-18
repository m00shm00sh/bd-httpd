using System.Security.Claims;
using EntityFramework.Exceptions.Common;
using Microsoft.AspNetCore.Http.HttpResults;

using aspnet.Auth;
using aspnet.Db;
using aspnet.Util;
using aspnet.Refreshes;

namespace aspnet.User;

internal static class RoutingExtensions
{
    extension(WebApplication app)
    {
        public void AddUserApiRoutes()
        {
            app.MapPost("/api/users",
                async Task<Results<Created<Response>, BadRequest<string>>> (
                    Request req, BdChirpyContext repo, CancellationToken ct) =>
                {
                    if (req is null || !InputValidation.IsValidEmail(req.Email)
                        || !InputValidation.IsValidNewPassword(req.Password))
                    {
                        return TypedResults.BadRequest("invalid request");
                    }
                    try
                    {
                        var res = await repo.CreateUser(req, ct);
                        return TypedResults.Created((Uri?)null, res);
                    }
                    catch (UniqueConstraintException)
                    {
                        return TypedResults.BadRequest("email already exists");
                    }
                })
                .WithName("CreateUser");
            
            app.MapPost("/api/login",
                async Task<Results<Ok<LoginResponse>, UnauthorizedHttpResult, BadRequest<string>>>(
                    Request req, BdChirpyContext repo, TokenService tokSvc, CancellationToken ct
                ) =>
                {
                    if (req is null || !InputValidation.IsValidEmail(req.Email)
                        || !InputValidation.IsValidLoginPassword(req.Password))
                    {
                        return TypedResults.BadRequest("invalid request");
                    }
                    var row = await repo.FindUserByEmail(req, ct);
                    if (row is null)
                        return TypedResults.Unauthorized();
                    var (details, pass) = row;
                    if (!await pass.VerifyPassword(req.Password))
                        return TypedResults.Unauthorized();
                    var jwt = tokSvc.GenerateToken(details.Id);
                    var refresh = await repo.CreateRefreshToken(details.Id, ct);
                    var r = details.ToLoginResponse(jwt, refresh);
                    return TypedResults.Ok(r);
                })
                .WithName("LoginUser");
            
            app.MapPut("/api/users",
                async Task<Results<Ok<Response>, UnauthorizedHttpResult, BadRequest<string>>> (
                    Request req, ClaimsPrincipal user, BdChirpyContext repo, CancellationToken ct) =>
                {
                    if (req is null || !InputValidation.IsValidEmail(req.Email)
                        || !InputValidation.IsValidNewPassword(req.Password))
                    {
                        return TypedResults.BadRequest("invalid request");
                    }
                    var userId = user.GetSubjectId();
                    if (userId is null)
                    {
                        return TypedResults.Unauthorized();
                    }
                    try
                    {
                        var r = await repo.UpdateUser(req, userId.Value, ct);
                        return r != null ? TypedResults.Ok(r) : TypedResults.Unauthorized();
                    }
                    catch (UniqueConstraintException)
                    {
                        return TypedResults.BadRequest("email already exists");
                    }
                })
                .AddEndpointFilter<JwtAuthorizationEndpointFilter>()
                .WithName("UpdateUser");
        }
    }
}