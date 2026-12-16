import { connection } from "next/server";

// Public settings for the browser, read when the server runs rather than when it's built, because
// the same image serves staging and production. Only public values belong here.
export async function GET() {
  await connection();
  return Response.json(
    {
      apiUrl: process.env.API_PUBLIC_URL ?? "", // empty: same address as the site
      supabaseUrl: process.env.SUPABASE_URL ?? "",
      supabaseAnonKey: process.env.SUPABASE_ANON_KEY ?? "",
    },
    { headers: { "Cache-Control": "no-store" } },
  );
}
