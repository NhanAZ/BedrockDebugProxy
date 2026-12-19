export type Setup = { Library: string; Proxy: string; Archive: string; Version: string; Protocol: number };
export type Profile = { Name: string; State: string; Expiry: string; Default: boolean };
export type Session = {
  Path: string;
  Name: string;
  Started: string;
  Ended: string;
  Target: string;
  Status: string;
  Events: number;
  Bytes: number;
  Errors: number;
};
export type Status = {
  Events: number;
  Packets: number;
  Payload: number;
  ScanError: string;
  Command: string;
  Running: boolean;
  PacksOnly: boolean;
  Stopping: boolean;
  Interactive: boolean;
  Path: string;
  Log: string;
  Output: string;
  Failure: string;
  Started: number;
  Finished: number;
  Exit: number;
  Clipped: boolean;
};
export type Request = { Command: string; Args: string[]; Output: string; ExternalVerifier?: boolean };
export type Picker = "dir" | "save" | "file";
type Bridge = {
  Setup(): Promise<Setup>;
  Accounts(): Promise<Profile[]>;
  Sessions(root: string): Promise<{ Sessions: Session[]; Skipped: number }>;
  Pick(mode: Picker, name: string): Promise<string>;
  OpenCapture(path: string, live: boolean): Promise<void>;
  CloseCapture(): Promise<void>;
  Start(request: Request): Promise<void>;
  Status(): Promise<Status>;
  Send(line: string): Promise<void>;
  Stop(): Promise<void>;
};
declare global {
  interface Window {
    runtime: {
      WindowIsMaximised(): Promise<boolean>;
      WindowSetSize(width: number, height: number): void;
      WindowCenter(): void;
      WindowToggleMaximise(): void;
      WindowMinimise(): void;
      Quit(): void;
    };
    go: { main: { Desktop: Bridge } };
  }
}
export const bridge = window.go.main.Desktop;
export const basename = (p: string) => p.split(/[\\/]/).pop() || p;
export function size(bytes: number) {
  const n = bytes ? Math.min(4, Math.floor(Math.log(bytes) / Math.log(1024))) : 0;
  return (
    (bytes / 1024 ** n).toLocaleString(undefined, { maximumFractionDigits: 1 }) +
    " " +
    ["B", "KiB", "MiB", "GiB", "TiB"][n]
  );
}
export const clock = (seconds: number) =>
  [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60, seconds % 60]
    .map((n) => String(n).padStart(2, "0"))
    .join(":");
