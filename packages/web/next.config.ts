import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  transpilePackages: ['ui'],
  env: {
    NEXT_PUBLIC_API_URL: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:3001',
    NEXT_PUBLIC_APP_NAME: process.env.NEXT_PUBLIC_APP_NAME || 'SaaS Boilerplate',
    NEXT_PUBLIC_APP_URL: process.env.NEXT_PUBLIC_APP_URL || 'http://localhost:3000',
  },
  // React 19 support
  experimental: {
    reactCompiler: false,
  },
};

export default nextConfig;
