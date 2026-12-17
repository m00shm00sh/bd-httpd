using System.Security.Cryptography;
using System.Text;

using aspnet.Util;

namespace aspnet.Auth;

internal class ApikeyEndpointFilter(IConfiguration configuration, string envName, string cfgName)
    : IEndpointFilter
{
    private readonly string _filterApiKey = _requireApiKey(configuration.GetFromEnvironmentOrConfig(envName, cfgName));

    private static string _requireApiKey(string key)
        => string.IsNullOrWhiteSpace(key)
            ? throw new InvalidOperationException("API key must not be blank")
            : key;

    public async ValueTask<object?> InvokeAsync(EndpointFilterInvocationContext context, EndpointFilterDelegate next)
    {
        var httpContext = context.HttpContext;
        string? apiKey = null;
        
        foreach (var s in httpContext.Request.Headers.Authorization)
        {
            if (string.IsNullOrWhiteSpace(s))
                continue;
            var toks = s.Split(' ', 2);
            if (toks is not ["ApiKey", _]) continue;
            apiKey = toks[1];
            break;
        }
        
        if (apiKey is null || !CryptographicOperations.FixedTimeEquals(
                Encoding.UTF8.GetBytes(apiKey), Encoding.UTF8.GetBytes(_filterApiKey)))
            return Results.Unauthorized();
        
        return await next(context);
    }
}