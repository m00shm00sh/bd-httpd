import { env, loadEnvFile } from 'node:process'

loadEnvFile()

type Config = {
	dbUrl: string
	isDev: boolean
	port: number
	jwtSecret: string
	jwtIssuer: string
	jwtExpireSecs: number
	jwtRefreshExpireSecs: number
	polkaKey: string
}

const envOrThrow = (k: string): string => {
	const v = env[k]
	if (!v || !v.trim())
		throw new Error(`missing envar ${k}`)
	return v
}

const envMinBytesOrThrow = (k: string, minBytes: number): string => {
	const v = envOrThrow(k)
	if (Buffer.byteLength(v, 'utf8') < minBytes)
		throw new Error(`${k} must be at least ${minBytes} bytes`)
	return v
}

const positiveIntEnv = (k: string, fallback: number): number => {
	const raw = env[k]
	if (!raw || !raw.trim())
		return fallback
	const value = Number.parseInt(raw)
	return Number.isFinite(value) && value > 0 ? value : fallback
}

export const config = {
	dbUrl: envOrThrow('DB_URL'),
	isDev: env['PLATFORM'] === 'dev',
	port: Number.parseInt(env['PORT'] ?? '8080'),
	jwtSecret: envMinBytesOrThrow('JWT_SECRET', 32),
	jwtIssuer: envOrThrow('JWT_ISSUER'),
	jwtExpireSecs: Number.parseInt(env['JWT_EXPIRE_SECS'] ?? '3600'),
	jwtRefreshExpireSecs: Number.parseInt(env['JWT_REFRESH_EXPIRE_SECS'] ?? '5184000'),
	polkaKey: envOrThrow('POLKA_KEY'),
	rateLimitMaxRequests: positiveIntEnv('RATE_LIMIT_MAX_REQUESTS', 100),
	rateLimitWindowSecs: positiveIntEnv('RATE_LIMIT_WINDOW_SECS', 60),
}

