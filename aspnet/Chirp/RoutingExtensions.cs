using System.Security.Claims;
using Microsoft.AspNetCore.Http.HttpResults;
using Microsoft.AspNetCore.Mvc;

using aspnet.Auth;
using aspnet.Db;
using aspnet.User;

namespace aspnet.Chirp;

internal static class RoutingExtensions
{
    extension(WebApplication app)
    {
        public void AddChirpApiRoutes()
        {
            app.MapPost("/api/chirps", CreateChirp)
                .AddEndpointFilter<JwtAuthorizationEndpointFilter>()
                .WithName("CreateChirp");

            app.MapGet("/api/chirps", GetAllChirps)
                .WithName("GetAllChirps");

            app.MapGet("/api/chirps/{id:guid}", GetChirpById)
                .WithName("GetChirpById");

            app.MapDelete("/api/chirps/{id:guid}", DeleteChirpById)
                .AddEndpointFilter<JwtAuthorizationEndpointFilter>()
                .WithName("DeleteChirp");
        }
    }

    public static Task<Results<Created<Response>, BadRequest<string>, UnauthorizedHttpResult>>
    CreateChirp(Request req, ClaimsPrincipal user, BdChirpyContext repo, CancellationToken ct)
    {
        var userId = user.GetSubjectId() ?? throw new InvalidOperationException("userId is null");
        return DoCreateChirp(req, userId, repo, ct);
    }
    public static async Task<Results<Created<Response>, BadRequest<string>, UnauthorizedHttpResult>>
    DoCreateChirp(Request req, Guid userId, BdChirpyContext repo, CancellationToken ct)
    {
        var isUserRed = await repo.IsUserRed(userId, ct);

        try
        {
            var cleanChirp = req.WithCleanBody(isUserRed ? 200 : 140);
            var response = await repo.CreateChirp(cleanChirp, userId, ct);
            return TypedResults.Created((Uri?)null, response);
        }
        catch (ArgumentOutOfRangeException e)
        {
            return TypedResults.BadRequest(e.Message);
        }
    }

    public static Task<List<Response>> GetAllChirps(BdChirpyContext repo, CancellationToken ct,
        [FromQuery(Name = "author_id")] Guid? authorId = null, string sort = "asc")
        => DoGetAllChirps(repo, authorId, sort, ct);
        
    public static async Task<List<Response>> DoGetAllChirps(BdChirpyContext repo, Guid? authorId, string sort,
        CancellationToken ct)
    {
        var reverseDirection = sort == "desc";
        return await repo.GetAllChirps(authorId, ct, reverseDirection);
    }

    // no parameter or service bindings here so no need to split the function
    public static async Task<Results<Ok<Response>, NotFound>> GetChirpById(Guid id, BdChirpyContext repo,
        CancellationToken ct)
    {
        var chirp = await repo.FindChirpById(id, ct);
        return chirp switch
        {
            null => TypedResults.NotFound(),
            _ => TypedResults.Ok(chirp)
        };
    }


    public static Task<Results<NoContent, UnauthorizedHttpResult, ForbidHttpResult, NotFound>>
    DeleteChirpById(Guid id, ClaimsPrincipal user, BdChirpyContext repo, CancellationToken ct)
    {
        var userId = user.GetSubjectId() ?? throw new InvalidOperationException("userId is null");
        return DoDeleteChirpById(id, userId, repo, ct);
    }
    
    public static async Task<Results<NoContent, UnauthorizedHttpResult, ForbidHttpResult, NotFound>>
    DoDeleteChirpById(Guid id, Guid userId, BdChirpyContext repo, CancellationToken ct)
    {
        return await repo.DeleteChirp(id, userId, ct) switch
        {
            RepositoryExtensions.DeleteResult.NotFound => TypedResults.NotFound(),
            RepositoryExtensions.DeleteResult.NotAllowed => TypedResults.Forbid(),
            RepositoryExtensions.DeleteResult.Ok => TypedResults.NoContent(),
            _ => throw new SystemException("unexpected result of delete")
        };
    }

}