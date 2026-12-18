using System.Text.RegularExpressions;

namespace aspnet.Util;

internal static partial class InputValidation
{
    private const int MaxEmailLength = 254;

    [GeneratedRegex(@"^[^@\s]+@[^@\s]+\.[^@\s]+$")]
    private static partial Regex EmailRegex();

    public static bool IsValidEmail(string? email)
        => !string.IsNullOrEmpty(email)
            && email.Length <= MaxEmailLength
            && EmailRegex().IsMatch(email);

    public static bool IsValidNewPassword(string? password)
        => !string.IsNullOrWhiteSpace(password);

    public static bool IsValidLoginPassword(string? password)
        => !string.IsNullOrWhiteSpace(password);
}
