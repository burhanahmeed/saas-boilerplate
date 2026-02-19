import Redis from 'ioredis';
import { config } from './config';

let redisClient: Redis | null = null;

export function getRedis(): Redis {
  if (!redisClient) {
    redisClient = new Redis(config.REDIS_URL, {
      maxRetriesPerRequest: 3,
      retryDelayOnFailover: 100,
      lazyConnect: true,
    });

    redisClient.on('error', (err) => {
      console.error('Redis error:', err);
    });

    redisClient.on('connect', () => {
      console.log('Redis connected');
    });
  }

  return redisClient;
}

export async function closeRedis(): Promise<void> {
  if (redisClient) {
    await redisClient.quit();
    redisClient = null;
  }
}

export interface CacheOptions {
  ttl?: number; // Time to live in seconds
}

export async function get<T>(key: string): Promise<T | null> {
  const redis = getRedis();
  const value = await redis.get(key);
  if (!value) return null;

  try {
    return JSON.parse(value) as T;
  } catch {
    return value as T;
  }
}

export async function set(key: string, value: unknown, options?: CacheOptions): Promise<void> {
  const redis = getRedis();
  const serialized = typeof value === 'string' ? value : JSON.stringify(value);

  if (options?.ttl) {
    await redis.setex(key, options.ttl, serialized);
  } else {
    await redis.set(key, serialized);
  }
}

export async function del(key: string): Promise<void> {
  const redis = getRedis();
  await redis.del(key);
}

export async function delPattern(pattern: string): Promise<void> {
  const redis = getRedis();
  const keys = await redis.keys(pattern);
  if (keys.length > 0) {
    await redis.del(...keys);
  }
}

export const cache = {
  get,
  set,
  del,
  delPattern,
};
