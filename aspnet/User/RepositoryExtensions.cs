using Microsoft.EntityFrameworkCore;

using aspnet.Db;
using aspnet.Util;

namespace aspnet.User;

internal static class RepositoryExtensions
{
    extension(BdChirpyContext ctx)
    {
        public async Task<Response> CreateUser(Request reqUser, CancellationToken ct)
        {
            var user = await reqUser.ToStorage();
            var dbUser = new Db.User
            {
                Email = user.Email,
                Pass = user.Password.Value
            };
            await ctx.Users.AddAsync(dbUser, ct);
            await ctx.SaveChangesAsync(ct);

            return new Response(
                Id: dbUser.Id, 
                CreatedAt: dbUser.CreatedAt.ToUtcOffset(), UpdatedAt: dbUser.UpdatedAt.ToUtcOffset(),
                Email: user.Email,
                IsChirpyRed: dbUser.IsChirpyRed
            );
        }

        public async Task<Tuple<Response, HashedPassword>?> FindUserByEmail(Request reqUser, CancellationToken ct)
        {
            var row = await ctx.Users.AsNoTracking().SingleOrDefaultAsync(u => u.Email == reqUser.Email, ct);
            if (row is null)
                return null;
            return Tuple.Create(
                new Response(
                    Id: row.Id,
                    CreatedAt: row.CreatedAt.ToUtcOffset(), UpdatedAt: row.UpdatedAt.ToUtcOffset(),
                    Email: row.Email, IsChirpyRed: row.IsChirpyRed
                ),
                HashedPassword.FromHashed(row.Pass)
            );
        }

        public async Task<Response?> UpdateUser(Request reqUser, Guid id, 
            CancellationToken ct)
        {
            var row = await ctx.Users.FindAsync([id], cancellationToken: ct);
            if (row is null)
                return null;
            var user = await reqUser.ToStorage();
            row.Email = user.Email;
            row.Pass = user.Password.Value;
            await ctx.SaveChangesAsync(ct);

            return new Response(
                Id: row.Id,
                CreatedAt: row.CreatedAt.ToUtcOffset(), UpdatedAt: row.UpdatedAt.ToUtcOffset(),
                Email: row.Email, IsChirpyRed: row.IsChirpyRed
            );
        }

        public async Task<bool> IsUserRed(Guid id, CancellationToken ct)
        {
            var row = await ctx.Users.FindAsync([id], ct);
            if (row is null)
                return false;
            return row.IsChirpyRed;
        }

        public async Task<bool> UpgradeUserToRed(Guid id, CancellationToken ct)
        {
            var row = await ctx.Users.FindAsync([id], ct);
            if (row is null)
                return false;
            row.IsChirpyRed = true;
            await ctx.SaveChangesAsync(ct);
            return true;
        }

        public async Task DeleteAllUsers(CancellationToken ct)
        {
            await ctx.Users.ExecuteDeleteAsync(ct);
        }
    }
}
