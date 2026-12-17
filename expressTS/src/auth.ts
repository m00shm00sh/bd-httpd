import { randomBytes } from 'node:crypto'
import { Request, Response, NextFunction } from 'express'
import argon2 from 'argon2'
import jwt from 'jsonwebtoken'
import type { JwtPayload } from 'jsonwebtoken'
import { config } from './config'
import { Unauthorized } from './errors'
import { userExists } from './db/user-queries'

export type HashedPassword = { value: string }

export const hashPassword = async (p: string) => ({value: await argon2.hash(p)})
export const checkPassword = async (p: string, hash: HashedPassword) => argon2.verify(hash.value, p)

type payload = Pick<JwtPayload, 'iss' | 'sub' | 'iat' | 'exp'>

export const generateJwt = (uid: string) => {
	const iat = Math.floor(Date.now() / 1000)
	const payload: payload = {
		iss: config.jwtIssuer,
		iat,
		exp: iat + config.jwtExpireSecs,
		sub: uid,
	}
	const token = jwt.sign(payload, config.jwtSecret, { algorithm: 'HS256' })
	return token
}

const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

const extractSubject = (bearer: string): string => {
	let decoded: JwtPayload
	try {
		decoded = jwt.verify(bearer, config.jwtSecret, {
			algorithms: ['HS256'],
			issuer: config.jwtIssuer,
		}) as JwtPayload
	} catch (e) {
		throw new Unauthorized('bad token')
	}
	if (typeof decoded !== 'object' || decoded === null)
		throw new Unauthorized('bad token')
	if (decoded.iss !== config.jwtIssuer)
		throw new Unauthorized('bad token')
	if (typeof decoded.sub !== 'string' || !UUID_PATTERN.test(decoded.sub))
		throw new Unauthorized('bad token')
	return decoded.sub
}

export const extractAuth = (req: Request, scheme: string) => {
	const auth: string[] | undefined = req.headersDistinct.authorization
	if (!auth || auth.length < 1)
		throw new Unauthorized('missing token')
	const toks = auth[0].split(' ', 2)
	if (toks.length != 2 || toks[0].toLowerCase() !== scheme)
		throw new Unauthorized('missing token')
	return toks[1]
}
export const extractBearer = (req: Request) => extractAuth(req, 'bearer')

// the typing for this is shoehorned so put it in its own function
const addUserToRequest = (req: Request, u: string) => {
	(req as unknown as Record<string, string>).user = u
}

export const getUserFromRequest = (req: Request): string => {
	const u = (req as unknown as Record<string, string | undefined>).user
	if (!u)
		throw Error('expected user')
	return u
}

export const requireJwt = async (req: Request, res: Response, next: NextFunction): Promise<void> => {
	try {
		const user = extractSubject(extractBearer(req))
		if (!(await userExists(user)))
			throw new Unauthorized('bad token')
		addUserToRequest(req, user)
		next()
	} catch (e) {
		next(e)
	}
}

export const createRefreshToken = () => randomBytes(32).toString('hex')

