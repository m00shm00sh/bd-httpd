using System.IdentityModel.Tokens.Jwt;
using System.Security.Claims;
using System.Text;
using Microsoft.IdentityModel.Tokens;

using aspnet.Util;

namespace aspnet.Auth;

internal class TokenService
{
    private readonly string _issuer;
    private readonly SymmetricSecurityKey _key;

    private static (string, SymmetricSecurityKey) _fetchFromConfig(IConfiguration configuration)
    {
        var issuer = configuration.GetFromEnvironmentOrConfig("JWT_ISSUER", "Jwt:Issuer");
        if (string.IsNullOrWhiteSpace(issuer))
            throw new InvalidOperationException("JWT issuer must not be blank");
        var secret = configuration.GetFromEnvironmentOrConfig("JWT_SECRET", "Jwt:Secret");
        var secretBytes = Encoding.UTF8.GetBytes(secret);
        if (secretBytes.Length < 32)
            throw new InvalidOperationException("JWT secret must be at least 32 bytes");
        return (issuer, new SymmetricSecurityKey(secretBytes));
    }

    public static TokenValidationParameters MakeJwtValidationParameters(IConfiguration configuration)
    { 
        var (issuer, key) = _fetchFromConfig(configuration);
        return new TokenValidationParameters
        {
            ValidateIssuer = true,
            ValidateAudience = false,
            ValidateLifetime = true,
            ValidateIssuerSigningKey = true,
            RequireExpirationTime = true,
            ValidAlgorithms = [SecurityAlgorithms.HmacSha256],
            ClockSkew = TimeSpan.Zero,
            ValidIssuer = issuer,
            IssuerSigningKey = key,
            NameClaimType = "name",
            RoleClaimType = "roles"
        };
    }

    public TokenService(IConfiguration configuration)
    {
        (_issuer, _key) = _fetchFromConfig(configuration);
    }

    public string GenerateToken(Guid userId)
    {
        var uidString = userId.ToString();
        var claims = new List<Claim>
        {
            new(JwtRegisteredClaimNames.Sub, uidString),
        };
        var creds = new SigningCredentials(_key, SecurityAlgorithms.HmacSha256);
        var token = new JwtSecurityToken(
            issuer: _issuer,
            claims: claims,
            notBefore: DateTime.UtcNow,
            expires: DateTime.UtcNow.AddHours(1),
            signingCredentials: creds
        );
        
        return new JwtSecurityTokenHandler().WriteToken(token);
    }
}

internal static class ExtractorExtensions
{
    public static Guid? GetSubjectId(this ClaimsPrincipal principal)
    {
        var sub = principal.FindFirst("sub");
        if (sub is null || !Guid.TryParse(sub.Value, out var id))
            return null;
        return id;
    }
}