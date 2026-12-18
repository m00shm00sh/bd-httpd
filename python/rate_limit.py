import math
import time
from collections.abc import Awaitable, Callable

from fastapi import Request
from limits import RateLimitItemPerSecond
from limits.storage import MemoryStorage
from limits.strategies import FixedWindowRateLimiter
from starlette.responses import PlainTextResponse, Response

from config import get_config

_storage = MemoryStorage()
_limiter = FixedWindowRateLimiter(_storage)
_item: RateLimitItemPerSecond | None = None


def _get_item() -> RateLimitItemPerSecond:
    global _item
    if _item is None:
        config = get_config()
        _item = RateLimitItemPerSecond(
            config.rate_limit_max_requests,
            config.rate_limit_window_secs,
        )
    return _item


async def rate_limit_middleware(
    request: Request,
    call_next: Callable[[Request], Awaitable[Response]],
) -> Response:
    if request.url.path.startswith("/api/"):
        client_host = request.client.host if request.client else "unknown"
        item = _get_item()
        if not _limiter.hit(item, "api", client_host):
            window = _limiter.get_window_stats(item, "api", client_host)
            retry_after = max(1, math.ceil(window.reset_time - time.time()))
            return PlainTextResponse(
                "Too many requests",
                status_code=429,
                headers={"Retry-After": str(retry_after)},
            )
    return await call_next(request)


def reset_rate_limit() -> None:
    _storage.reset()
