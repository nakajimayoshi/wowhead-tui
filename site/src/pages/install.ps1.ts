import type { APIRoute } from "astro";
import { installScript } from "../lib/install";

export const GET: APIRoute = ({ site }) =>
  new Response(installScript("ps1", site), { headers: { "Content-Type": "text/plain; charset=utf-8" } });
