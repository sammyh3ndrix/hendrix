// Liveness check for Docker and Caddy. Static on purpose: it only proves the server answers.
export function GET() {
  return Response.json({ status: "ok", service: "web" });
}
