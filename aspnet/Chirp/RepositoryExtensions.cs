using Microsoft.EntityFrameworkCore;
using aspnet.Db;
using aspnet.Util;

namespace aspnet.Chirp;

internal static class RepositoryExtensions
{
    extension(BdChirpyContext ctx)
    {
        public async Task<Response> CreateChirp(Request reqChirp, Guid userId,
            CancellationToken ct)
        {
            var dbChirp = new Db.Chirp
            {
                Body = reqChirp.Body,
                UserId = userId
            };
            await ctx.Chirps.AddAsync(dbChirp, ct);
            await ctx.SaveChangesAsync(ct);

            return new Response(
                Id: dbChirp.Id, 
                CreatedAt: dbChirp.CreatedAt.ToUtcOffset(),
                UpdatedAt: dbChirp.UpdatedAt.ToUtcOffset(),
                Body: dbChirp.Body,
                UserId: userId
            );
        }

        public async Task<List<Response>> GetAllChirps(Guid? userId, CancellationToken ct,
            bool reverseOrder = false)
        {
            var q = ctx.Chirps.AsNoTracking();
            if (userId.HasValue)
                q = q.Where(x => x.UserId == userId.Value);
            q = !reverseOrder ? q.OrderBy(e => e.CreatedAt) : q.OrderByDescending(e => e.CreatedAt);
             
            var list = await q.AsAsyncEnumerable()
                .Select(chirp => new Response(
                    Id: chirp.Id,
                    CreatedAt: chirp.CreatedAt.ToUtcOffset(),
                    UpdatedAt: chirp.UpdatedAt.ToUtcOffset(),
                    Body: chirp.Body,
                    UserId: chirp.UserId
                ))
                .ToListAsync(ct);
            return list;
        }

        public async Task<Response?> FindChirpById(Guid chirpId, CancellationToken ct)
        {
            var row = await ctx.Chirps.SingleOrDefaultAsync(x => x.Id == chirpId, ct);
            if (row is null)
                return null;
            return new Response(
                Id: row.Id,
                CreatedAt: row.CreatedAt.ToUtcOffset(),
                UpdatedAt: row.UpdatedAt.ToUtcOffset(),
                Body: row.Body,
                UserId: row.UserId
            );
        }

        public async Task<DeleteResult> DeleteChirp(Guid chirpId, Guid userId,
            CancellationToken ct)
        {
            // do the authentication check in the repository layer because we need the entity row for the delete.
            var chirp = await ctx.Chirps.FindAsync([chirpId], ct);
            if (chirp is null)
                return DeleteResult.NotFound;
            if (chirp.UserId != userId)
                return DeleteResult.NotAllowed;
            ctx.Chirps.Remove(chirp);
            await ctx.SaveChangesAsync(ct);
            return DeleteResult.Ok;
        }
    }

    public enum DeleteResult
    {
        Ok,
        NotFound,
        NotAllowed
    }
}