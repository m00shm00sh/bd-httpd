using Microsoft.AspNetCore.Http.HttpResults;
using Microsoft.AspNetCore.Mvc;

using aspnet.Auth;
using aspnet.Db;

namespace aspnet.Refreshes;

internal static class RoutingExtensions
{
    extension(WebApplication app)
    {
        public void AddRefreshRoutes()
        {
            app.MapPost("/api/refresh", LoginByRefreshToken)
                .WithName("LoginByRefreshToken");

            app.MapPost("/api/revoke", RevokeRefreshToken)
                .WithName("RevokeRefreshToken");
        }
    }

    public static async Task<Results<Ok<Response>, UnauthorizedHttpResult>>
    LoginByRefreshToken([FromHeader(Name = "Authorization")] string[]? auth, TokenService tokSvc, BdChirpyContext repo,
        CancellationToken ct)
    {
        var bearer = auth._getBearer();
        if (bearer is null) return TypedResults.Unauthorized();
        var userId = await repo.FindUserByRefreshToken(bearer, ct);
        if (userId is null) return TypedResults.Unauthorized();
        var token = tokSvc.GenerateToken(userId.Value);
        return TypedResults.Ok(new Response(token));
    }
    
    public static async Task<NoContent> RevokeRefreshToken([FromHeader(Name = "Authorization")] string[]? auth,
        BdChirpyContext repo, CancellationToken ct)
    {
        var bearer = auth._getBearer();
        if (bearer is null) return TypedResults.NoContent();
        await repo.RevokeRefreshToken(bearer, ct);
        return TypedResults.NoContent();
    }   

    private static string? _getBearer(this string[]? auth)
    {
        if (auth is null)
            return null;
        string? bearer = null;
        
        foreach (var s in auth)
        {
            if (string.IsNullOrWhiteSpace(s))
                continue;
            var toks = s.Split(' ', 2);
            if (toks is not ["Bearer", _]) continue;
            bearer = toks[1];
            break;
        }
        
        return bearer;
    }
}