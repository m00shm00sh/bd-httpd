import logging
from uuid import uuid4

from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse, PlainTextResponse
from starlette.exceptions import HTTPException as StarletteHTTPException

import routes.admin
import routes.user
import routes.refresh
import routes.chirp
import routes.polka

from hitcount import HitcountStaticFiles
from rate_limit import rate_limit_middleware

logger = logging.getLogger(__name__)

MAX_REQUEST_BODY_BYTES = 1_000_000

app = FastAPI()
app.middleware("http")(rate_limit_middleware)


@app.middleware("http")
async def request_context_middleware(request: Request, call_next):
    request_id = uuid4().hex
    request.state.request_id = request_id
    content_length = request.headers.get("content-length")
    if content_length is not None:
        try:
            if int(content_length) > MAX_REQUEST_BODY_BYTES:
                return JSONResponse(
                    status_code=413,
                    content={"error": "request body too large"},
                    headers={"X-Request-ID": request_id},
                )
        except ValueError:
            return JSONResponse(
                status_code=400,
                content={"error": "invalid request"},
                headers={"X-Request-ID": request_id},
            )
    try:
        response = await call_next(request)
    except Exception:
        logger.exception(
            "unhandled request error request_id=%s method=%s path=%s",
            request_id,
            request.method,
            request.url.path,
        )
        return JSONResponse(
            status_code=500,
            content={"error": "internal server error"},
            headers={"X-Request-ID": request_id},
        )
    response.headers["X-Request-ID"] = request_id
    return response


@app.exception_handler(RequestValidationError)
async def validation_exception_handler(request: Request, exc: RequestValidationError):
    request_id = getattr(request.state, "request_id", "")
    fields = [
        (error.get("loc"), error.get("type"))
        for error in exc.errors()
    ]
    logger.warning(
        "request validation failed request_id=%s path=%s fields=%s",
        request_id,
        request.url.path,
        fields,
    )
    return JSONResponse(
        status_code=400,
        content={"error": "invalid request"},
        headers={"X-Request-ID": request_id},
    )


@app.exception_handler(StarletteHTTPException)
async def http_exception_handler(request: Request, exc: StarletteHTTPException):
    request_id = getattr(request.state, "request_id", "")
    return JSONResponse(
        status_code=exc.status_code,
        content={"error": str(exc.detail)},
        headers={"X-Request-ID": request_id},
    )


app.mount("/app/", HitcountStaticFiles(directory="../static"))

@app.get("/api/healthz", response_class=PlainTextResponse)
async def healthz():
    return "OK"

app.include_router(routes.admin.router)
app.include_router(routes.user.router)
app.include_router(routes.refresh.router)
app.include_router(routes.polka.router)
app.include_router(routes.chirp.router)

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, port=8080)
