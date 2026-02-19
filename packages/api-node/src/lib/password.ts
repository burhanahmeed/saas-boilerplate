import crypto from 'crypto';

const SALT_LENGTH = 16;
const KEY_LENGTH = 64;
const ITERATIONS = 100000;

export async function hashPassword(password: string): Promise<string> {
  return new Promise((resolve, reject) => {
    crypto.randomBytes(SALT_LENGTH, (err, salt) => {
      if (err) return reject(err);

      crypto.pbkdf2(password, salt, ITERATIONS, KEY_LENGTH, 'sha512', (err, derivedKey) => {
        if (err) return reject(err);

        const hash = salt.toString('base64') + '.' + derivedKey.toString('base64');
        resolve(hash);
      });
    });
  });
}

export async function verifyPassword(password: string, hash: string): Promise<boolean> {
  return new Promise((resolve, reject) => {
    const [saltBase64, keyBase64] = hash.split('.');
    if (!saltBase64 || !keyBase64) return resolve(false);

    const salt = Buffer.from(saltBase64, 'base64');

    crypto.pbkdf2(password, salt, ITERATIONS, KEY_LENGTH, 'sha512', (err, derivedKey) => {
      if (err) return reject(err);

      const derivedKeyBase64 = derivedKey.toString('base64');
      resolve(derivedKeyBase64 === keyBase64);
    });
  });
}

export function generateResetToken(): string {
  return crypto.randomBytes(32).toString('base64url');
}
