import { NextFunction, Request, Response } from "express"
import { ZodError } from "zod"

export class BadRequest extends Error {
	readonly rc: number
	constructor(message: string, rc?: number) {
		super(message)
		if (typeof rc === 'number')
			this.rc = rc!
		else
			this.rc = 400
	}
}

export class Unauthorized extends BadRequest {
	constructor(message: string) {
		super(message, 401)
	}
}

export class Forbidden extends BadRequest {
	constructor(message: string) {
		super(message, 403)
	}
}

export class NotFound extends BadRequest {
	constructor(message: string) {
		super(message, 404)
	}
}

type BodyParserError = Error & {
	status?: number
	type?: string
}

export const handleError = (e: BodyParserError, req: Request, res: Response, next: NextFunction) => {
	const requestId = String(res.locals.requestId ?? "-")
	if (e instanceof BadRequest) {
		console.warn(`[${requestId}] client error status=${e.rc} message=${e.message}`)
		res.status(e.rc).json({"error": e.message})
		return
	}
	if (e instanceof ZodError) {
		console.warn(`[${requestId}] validation failed issues=${e.issues.length}`)
		res.status(400).json({"error": "invalid request"})
		return
	}
	if (e.type === 'entity.too.large' || e.status === 413) {
		console.warn(`[${requestId}] request body too large`)
		res.status(413).json({"error": "request body too large"})
		return
	}
	if (e.type === 'entity.parse.failed' || (e instanceof SyntaxError && e.status === 400)) {
		console.warn(`[${requestId}] malformed request body`)
		res.status(400).json({"error": "invalid request"})
		return
	}
	console.error(`[${requestId}] unhandled request error`, e)
	res.status(500).json({"error": "internal server error"})
}
