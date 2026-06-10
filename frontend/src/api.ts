// Typed wrappers over the Wails-injected bindings (window.go.*).
// Keeping all backend calls here gives one place to adjust if bindings move.

import type {
  AppInfo,
  AuditLogEntry,
  Backup,
  CreateProfileByPhoneInput,
  DashboardStats,
  ImportSessionFileInput,
  ImportTDataInput,
  LaunchHistoryEntry,
  LaunchResult,
  Profile,
  Proxy,
  ProxyInput,
  SessionFormatInfo,
  Settings,
  TDataScan,
  TDataValidation,
  UpdateProfileInput,
} from "./types";

declare global {
  interface Window {
    go: any;
    runtime: any;
  }
}

function svc(name: string): any {
  return window.go?.services?.[name] ?? missing(name);
}
function main(name: string): any {
  return window.go?.main?.[name] ?? missing(name);
}
function missing(name: string): any {
  return new Proxy(
    {},
    {
      get() {
        return () => Promise.reject(new Error(`${name} binding unavailable (run inside Wails)`));
      },
    }
  );
}

export const ProfileAPI = {
  list: (): Promise<Profile[]> => svc("ProfileService").ListProfiles(),
  search: (query: string, tag: string, status: string): Promise<Profile[]> =>
    svc("ProfileService").SearchProfiles(query, tag, status),
  get: (id: number): Promise<Profile> => svc("ProfileService").GetProfile(id),
  createByPhone: (input: CreateProfileByPhoneInput): Promise<Profile> =>
    svc("ProfileService").CreateProfileByPhoneDraft(input),
  importTData: (input: ImportTDataInput): Promise<Profile> =>
    svc("ProfileService").ImportTDataProfile(input),
  update: (id: number, input: UpdateProfileInput): Promise<Profile> =>
    svc("ProfileService").UpdateProfile(id, input),
  archive: (id: number): Promise<void> => svc("ProfileService").ArchiveProfile(id),
  unarchive: (id: number): Promise<void> => svc("ProfileService").UnarchiveProfile(id),
  deleteMetadataOnly: (id: number): Promise<void> =>
    svc("ProfileService").DeleteProfileMetadataOnly(id),
  assignTags: (ids: number[], tags: string[]): Promise<void> =>
    svc("ProfileService").AssignTags(ids, tags),
  assignProxy: (ids: number[], proxyId: number | null): Promise<void> =>
    svc("ProfileService").AssignProxy(ids, proxyId),
  listTags: (): Promise<string[]> => svc("ProfileService").ListTags(),
};

export const LaunchAPI = {
  launch: (id: number, withProxyLink: boolean): Promise<LaunchResult> =>
    svc("LaunchService").LaunchProfile(id, withProxyLink),
  launchBatch: (ids: number[], withProxyLinks: boolean): Promise<number> =>
    svc("LaunchService").LaunchProfilesBatch(ids, withProxyLinks),
  isRunning: (id: number): Promise<boolean> => svc("LaunchService").IsProfileRunning(id),
  markClosed: (id: number): Promise<void> => svc("LaunchService").MarkProfileClosed(id),
  history: (limit: number): Promise<LaunchHistoryEntry[]> =>
    svc("LaunchService").ListLaunchHistory(limit),
};

export const ProxyAPI = {
  list: (): Promise<Proxy[]> => svc("ProxyService").ListProxies(),
  create: (input: ProxyInput): Promise<Proxy> => svc("ProxyService").CreateProxy(input),
  update: (id: number, input: ProxyInput): Promise<Proxy> =>
    svc("ProxyService").UpdateProxy(id, input),
  remove: (id: number): Promise<void> => svc("ProxyService").DeleteProxy(id),
  testTCP: (id: number): Promise<string> => svc("ProxyService").TestProxyTCP(id),
  deepLink: (id: number): Promise<string> => svc("ProxyService").GenerateProxyDeepLink(id),
};

export const BackupAPI = {
  list: (): Promise<Backup[]> => svc("BackupService").ListBackups(),
  backupProfile: (id: number, password: string): Promise<Backup> =>
    svc("BackupService").BackupProfile(id, password),
  backupBatch: (ids: number[], password: string): Promise<number> =>
    svc("BackupService").BackupProfilesBatch(ids, password),
  restoreToNew: (backupId: number, title: string, password: string): Promise<Profile> =>
    svc("BackupService").RestoreToNewProfile(backupId, title, password),
  restoreOver: (backupId: number, profileId: number, confirm: string, password: string): Promise<void> =>
    svc("BackupService").RestoreOverExistingWithSafetyBackup(backupId, profileId, confirm, password),
  remove: (backupId: number): Promise<void> => svc("BackupService").DeleteBackup(backupId),
};

export const TDataAPI = {
  validatePath: (path: string): Promise<TDataValidation> =>
    svc("TDataService").ValidateTDataPath(path),
  scan: (profileId: number): Promise<TDataScan> => svc("TDataService").ScanProfileData(profileId),
  latestScan: (profileId: number): Promise<TDataScan | null> =>
    svc("TDataService").LatestScan(profileId),
};

export const SessionFileAPI = {
  validate: (path: string): Promise<SessionFormatInfo> =>
    svc("SessionFileService").ValidateKnownSessionFormat(path),
  importFile: (input: ImportSessionFileInput): Promise<Profile> =>
    svc("SessionFileService").ImportSessionFileMetadata(input),
  list: (): Promise<Profile[]> => svc("SessionFileService").ListSessionFileProfiles(),
};

export const SettingsAPI = {
  get: (): Promise<Settings> => svc("SettingsService").GetSettings(),
  update: (s: Settings): Promise<Settings> => svc("SettingsService").UpdateSettings(s),
};

export const AuditAPI = {
  list: (limit: number): Promise<AuditLogEntry[]> => svc("AuditLogService").ListLogs(limit),
};

export const DashboardAPI = {
  stats: (): Promise<DashboardStats> => svc("DashboardService").GetStats(),
};

export const SystemAPI = {
  selectDirectory: (title: string): Promise<string> => main("SystemService").SelectDirectory(title),
  selectFile: (title: string): Promise<string> => main("SystemService").SelectFile(title),
  openFolder: (path: string): Promise<void> => main("SystemService").OpenFolder(path),
  openProfileFolder: (id: number): Promise<void> => main("SystemService").OpenProfileFolder(id),
  openProxyLink: (proxyId: number): Promise<string> => main("SystemService").OpenProxyLink(proxyId),
  openProxyLinkForProfile: (profileId: number): Promise<string> =>
    main("SystemService").OpenProxyLinkForProfile(profileId),
  appInfo: (): Promise<AppInfo> => main("SystemService").GetAppInfo(),
};

export function onEvent<T = any>(name: string, cb: (data: T) => void): () => void {
  if (!window.runtime?.EventsOn) return () => {};
  window.runtime.EventsOn(name, cb);
  return () => window.runtime.EventsOff?.(name);
}

export async function copyText(text: string): Promise<void> {
  if (window.runtime?.ClipboardSetText) {
    await window.runtime.ClipboardSetText(text);
    return;
  }
  await navigator.clipboard.writeText(text);
}

export function errMsg(e: unknown): string {
  if (typeof e === "string") return e;
  if (e instanceof Error) return e.message;
  return String(e);
}
