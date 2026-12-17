namespace aspnet.Util;

internal static class DateTimeExtensions
{
    public static DateTimeOffset ToUtcOffset(this DateTime value) =>
        new(DateTime.SpecifyKind(value, DateTimeKind.Utc));
}
