import math
import time
from collections import OrderedDict
from collections.abc import Awaitable, Callable
from threading import Lock

from fastapi import Request
from starlette.responses import PlainTextResponse, Response

from config import get_config

_DEFAULT_MAX_ENTRIES = 100_000


class _FixedWindowState:
    def __init__(self, max_entries: int = _DEFAULT_MAX_ENTRIES) -> None:
        self._lock = Lock()
        self._entries: OrderedDict[str, tuple[int, int]] = OrderedDict()
        self._max_entries = max_entries

    def allow(self, key: str, limit: int, window_secs: int) -> tuple[bool, int]:
        now = time.monotonic()
        window_number = int(now // window_secs)
        with self._lock:
            entry = self._entries.get(key)
            if entry is None or entry[0] != window_number:
                if len(self._entries) >= self._max_entries:
                    self._evict_locked()
                self._entries[key] = (window_number, 0)
                self._entries.move_to_end(key)
                entry = self._entries[key]
            count = entry[1] + 1
            self._entries[key] = (window_number, count)
            self._entries.move_to_end(key)
            if count <= limit:
                return True, 0
            reset_in = max(1, math.ceil(window_secs - (now % window_secs)))
            return False, reset_in

    def _evict_locked(self) -> None:
        while self._entries:
            # Drop obviously stale windows first, then the least-recently-used key.
            key, (window_number, _) = next(iter(self._entries.items()))
            del self._entries[key]
            if len(self._entries) < self._max_entries:
                return

    def reset(self) -> None:
        with self._lock:
            self._entries.clear()


_state = _FixedWindowState()
_config = None


def _get_config():
    global _config
    if _config is None:
        _config = get_config()
    return _config


async def rate_limit_middleware(
    request: Request,
    call_next: Callable[[Request], Awaitable[Response]],
) -> Response:
    if request.url.path.startswith("/api/"):
        client_host = request.client.host if request.client else "unknown"
        config = _get_config()
        allowed, retry_after = _state.allow(
            client_host,
            config.rate_limit_max_requests,
            config.rate_limit_window_secs,
        )
        if not allowed:
            return PlainTextResponse(
                "Too many requests",
                status_code=429,
                headers={"Retry-After": str(retry_after)},
            )
    return await call_next(request)


def reset_rate_limit() -> None:
    _state.reset()
