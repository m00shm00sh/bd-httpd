using System.Globalization;
using System.IdentityModel.Tokens.Jwt;
using System.Text.Json;
using System.Threading.RateLimiting;
using Microsoft.AspNetCore.Authentication.JwtBearer;
using Microsoft.AspNetCore.OpenApi;
using Microsoft.AspNetCore.RateLimiting;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.DependencyInjection;

using EntityFramework.Exceptions.PostgreSQL;

using aspnet.Auth;
using aspnet.Chirp;
using aspnet.Db;
using aspnet.Misc;
using aspnet.RateLimiting;
using aspnet.Refreshes;
using aspnet.User;
using aspnet.Util;
using aspnet.Webhooks;

var builder = WebApplication.CreateBuilder(args);

builder.Services.AddDbContext<BdChirpyContext>(options =>
    options.UseNpgsql(builder.Configuration.GetFromEnvironmentOrConfig(
        "DB_URL", "ConnectionStrings:DbUrl")
    ).UseExceptionProcessor()
);
builder.Services.AddOpenApi(options =>
    options.CreateSchemaReferenceId = t =>
    {
        var fn = t.Type.FullName;
        return fn?.StartsWith("aspnet.") == true
            ? fn["aspnet.".Length..]
            : OpenApiOptions.CreateDefaultSchemaReferenceId(t);
    }
);
builder.Services.AddScoped<TokenService>();
JwtSecurityTokenHandler.DefaultMapInboundClaims = false;
builder.Services.AddAuthentication(JwtBearerDefaults.AuthenticationScheme)
    .AddJwtBearer(options =>
    {
        options.TokenValidationParameters = TokenService.MakeJwtValidationParameters(builder.Configuration);
        options.Events = new JwtBearerEvents
        {
            OnTokenValidated = async context =>
            {
                var userId = context.Principal?.GetSubjectId();
                if (userId is null)
                {
                    context.Fail("invalid subject");
                    return;
                }
                var db = context.HttpContext.RequestServices.GetRequiredService<BdChirpyContext>();
                var exists = await db.Users.AnyAsync(
                    u => u.Id == userId.Value, context.HttpContext.RequestAborted);
                if (!exists)
                    context.Fail("user not found");
            }
        };
    });
builder.Services.Configure<Microsoft.AspNetCore.Http.Json.JsonOptions>(options =>
{
    options.SerializerOptions.PropertyNamingPolicy = JsonNamingPolicy.SnakeCaseLower;
});
builder.Services.AddHttpLogging(_ =>
{
});

builder.Logging.AddConsole();
builder.Logging.AddDebug();

var rateLimitMaxRequests = PositiveEnvInt("RATE_LIMIT_MAX_REQUESTS", 100);
var rateLimitWindowSecs = PositiveEnvInt("RATE_LIMIT_WINDOW_SECS", 60);
var rateLimitGeneration = new RateLimitGeneration();
builder.Services.AddSingleton(rateLimitGeneration);
builder.Services.AddRateLimiter(options =>
{
    options.RejectionStatusCode = StatusCodes.Status429TooManyRequests;
    options.GlobalLimiter = PartitionedRateLimiter.Create<HttpContext, string>(httpContext =>
    {
        if (!httpContext.Request.Path.StartsWithSegments("/api"))
            return RateLimitPartition.GetNoLimiter("non-api");

        var clientKey = httpContext.Connection.RemoteIpAddress?.ToString() ?? "unknown";
        var partitionKey = $"{rateLimitGeneration.Current}:{clientKey}";
        return RateLimitPartition.GetTokenBucketLimiter(partitionKey, _ => new TokenBucketRateLimiterOptions
        {
            AutoReplenishment = true,
            TokenLimit = rateLimitMaxRequests,
            TokensPerPeriod = rateLimitMaxRequests,
            ReplenishmentPeriod = TimeSpan.FromSeconds(rateLimitWindowSecs),
            QueueLimit = 0,
            QueueProcessingOrder = QueueProcessingOrder.OldestFirst,
        });
    });
    options.OnRejected = async (context, cancellationToken) =>
    {
        context.HttpContext.Response.StatusCode = StatusCodes.Status429TooManyRequests;
        if (context.Lease.TryGetMetadata(MetadataName.RetryAfter, out var retryAfter))
        {
            var seconds = Math.Max(1, (long)Math.Ceiling(retryAfter.TotalSeconds));
            context.HttpContext.Response.Headers.RetryAfter = seconds.ToString(CultureInfo.InvariantCulture);
        }
        context.HttpContext.Response.ContentType = "text/plain; charset=utf-8";
        await context.HttpContext.Response.WriteAsync("Too many requests", cancellationToken);
    };
});

var app = builder.Build();

app.Use(async (context, next) =>
{
    var requestId = Guid.NewGuid().ToString();
    context.TraceIdentifier = requestId;
    context.Response.Headers["X-Request-ID"] = requestId;
    try
    {
        await next();
    }
    catch (Exception ex)
    {
        var logger = context.RequestServices.GetRequiredService<ILoggerFactory>()
            .CreateLogger("UnhandledException");
        logger.LogError(
            ex,
            "Unhandled request error request_id={RequestId} method={Method} path={Path}",
            requestId,
            context.Request.Method,
            context.Request.Path);
        if (!context.Response.HasStarted)
        {
            context.Response.Clear();
            context.Response.StatusCode = StatusCodes.Status500InternalServerError;
            context.Response.ContentType = "application/json; charset=utf-8";
            await context.Response.WriteAsync("{\"error\":\"internal server error\"}");
        }
    }
});
app.UseRateLimiter();
app.UseAuthentication();

// Configure the HTTP request pipeline.
if (app.Environment.IsDevelopment())
{
    app.MapOpenApi();
}

app.UseHttpsRedirection();
app.UseHttpLogging();

app.AddMiscApiRoutes();
app.AddUserApiRoutes();
app.AddRefreshRoutes();
app.AddWebhookApiRoutes();
app.AddChirpApiRoutes();
app.Run();

static int PositiveEnvInt(string name, int fallback)
{
    var raw = Environment.GetEnvironmentVariable(name);
    return int.TryParse(raw, out var value) && value > 0 ? value : fallback;
}
