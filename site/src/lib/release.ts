export const repo = import.meta.env.PUBLIC_REPO || "OWNER/wowhead-terminal";
export const repoURL = `https://github.com/${repo}`;
export const releasesURL = `${repoURL}/releases`;

export type OS = "windows" | "darwin" | "linux";
export type Arch = "amd64" | "arm64";

export interface Target {
  os: OS;
  arch: Arch;
  label: string;
  asset: string;
  url: string;
}

const make = (os: OS, arch: Arch, label: string): Target => {
  const asset = `wowhead-terminal_${os}_${arch}.${os === "windows" ? "zip" : "tar.gz"}`;
  return { os, arch, label, asset, url: `${releasesURL}/latest/download/${asset}` };
};

export const targets: Target[] = [
  make("darwin", "arm64", "macOS · Apple Silicon"),
  make("darwin", "amd64", "macOS · Intel"),
  make("windows", "amd64", "Windows · x64"),
  make("windows", "arm64", "Windows · ARM64"),
  make("linux", "amd64", "Linux · x64"),
  make("linux", "arm64", "Linux · ARM64"),
];

export const checksumsURL = `${releasesURL}/latest/download/checksums.txt`;
