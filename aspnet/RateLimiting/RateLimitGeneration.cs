namespace aspnet.RateLimiting;

internal sealed class RateLimitGeneration
{
    private long _value;

    public long Current => Interlocked.Read(ref _value);

    public void Reset()
    {
        Interlocked.Increment(ref _value);
    }
}
