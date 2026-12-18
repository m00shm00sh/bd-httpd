import { rateLimit, MemoryStore } from 'express-rate-limit'

import { config } from './config'

const store = new MemoryStore()

export const apiRateLimit = rateLimit({
	windowMs: config.rateLimitWindowSecs * 1000,
	limit: config.rateLimitMaxRequests,
	statusCode: 429,
	standardHeaders: 'draft-8',
	legacyHeaders: false,
	store,
	message: 'Too many requests',
	handler: (req, res, _next, options) => {
		res.status(options.statusCode).type('text/plain').send(options.message)
	},
})

export const resetRateLimit = async (): Promise<void> => {
	await store.resetAll()
}
