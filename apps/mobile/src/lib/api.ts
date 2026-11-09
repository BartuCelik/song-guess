const API_URL = process.env.EXPO_PUBLIC_API_URL;

export type Health = {
  httpStatus: number;
  status: string;
  db: string;
};

// /health returns a JSON body for both 200 and 503, so a 503 is a result, not an error.
export async function getHealth(): Promise<Health> {
  if (!API_URL) {
    throw new Error('EXPO_PUBLIC_API_URL is not set');
  }
  const res = await fetch(`${API_URL}/health`);
  const body = await res.json();
  return { httpStatus: res.status, status: body.status, db: body.db };
}
