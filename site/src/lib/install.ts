import sh from "../install/install.sh?raw";
import ps1 from "../install/install.ps1?raw";
import { repo } from "./release";

export function siteBase(site: URL | undefined): string {
  return new URL(import.meta.env.BASE_URL.replace(/\/?$/, "/"), site ?? "https://example.github.io").href;
}

export function installScript(kind: "sh" | "ps1", site: URL | undefined): string {
  if (!/^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(repo)) {
    throw new Error(`refusing to build install scripts for invalid repo "${repo}"`);
  }
  const host = siteBase(site).replace(/^https?:\/\//, "");
  return (kind === "sh" ? sh : ps1).replaceAll("__REPO__", repo).replaceAll("__SITE__", host);
}
