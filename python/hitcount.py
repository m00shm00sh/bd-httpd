from threading import Lock

from starlette.responses import Response
from starlette.staticfiles import StaticFiles
from starlette.types import Scope

_lock = Lock()
_count = 0


class HitcountStaticFiles(StaticFiles):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, **kwargs, html=True)

    async def get_response(self, path: str, scope: Scope) -> Response:
        response = await super().get_response(path, scope)
        global _count
        with _lock:
            _count += 1
        return response


def hit_count() -> int:
    with _lock:
        return _count


def reset_hit_count() -> None:
    global _count
    with _lock:
        _count = 0
