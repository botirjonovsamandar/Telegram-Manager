// Mirrors of the Go models (internal/models) as serialized by Wails.

export type ProviderType =
  | "desktop_workdir"
  | "imported_tdata"
  | "external_tdata"
  | "session_file"
  | "tdlib_profile";

export type Launchability =
  | "launchable"
  | "needs_login"
  | "not_supported"
  | "broken_path"
  | "proxy_missing";

export type ProfileStatus = "active" | "needs_login" | "archived";
export type ProxyType = "socks5" | "mtproto" | "http";
export type ProxyStatus = "active" | "disabled" | "failed";

export interface Profile {
  id: number;
  code: string;
  title: string;
  displayName: string;
  username: string;
  phoneMask: string;
  purpose: string;
  tags: string[];
  status: ProfileStatus;
  providerType: ProviderType;
  launchability: Launchability;
  profilePath: string;
  tdataPath: string;
  sessionFilePath: string;
  telegramExePath: string;
  proxyId: number | null;
  notes: string;
  isFavorite: boolean;
  createdAt: string;
  updatedAt: string;
  lastOpenedAt: string | null;
  lastBackupAt: string | null;
  checkDueAt: string | null;
  importedAt: string | null;
  sourceNote: string;
  proxyName: string;
  running: boolean;
  pid: number;
}

export interface Proxy {
  id: number;
  name: string;
  type: ProxyType;
  host: string;
  port: number;
  username: string;
  hasPassword: boolean;
  hasSecret: boolean;
  country: string;
  city: string;
  provider: string;
  status: ProxyStatus;
  lastCheckedAt: string | null;
  notes: string;
  createdAt: string;
  updatedAt: string;
  assignedProfilesCount: number;
}

export interface ProxyInput {
  name: string;
  type: ProxyType;
  host: string;
  port: number;
  username: string;
  password: string;
  secret: string;
  country: string;
  city: string;
  provider: string;
  status: ProxyStatus | "";
  notes: string;
}

export interface LaunchHistoryEntry {
  id: number;
  profileId: number;
  profileCode: string;
  profileTitle: string;
  launchedAt: string;
  closedAt: string | null;
  processId: number | null;
  workdir: string;
  proxyId: number | null;
  result: string;
  errorMessage: string;
}

export interface Backup {
  id: number;
  profileId: number;
  profileCode: string;
  profileTitle: string;
  backupPath: string;
  manifestPath: string;
  sizeBytes: number;
  filesCount: number;
  encrypted: boolean;
  createdAt: string;
  status: string;
  errorMessage: string;
}

export interface TDataScan {
  id: number;
  profileId: number;
  scannedAt: string;
  path: string;
  exists: boolean;
  sizeBytes: number;
  fileCount: number;
  lastModifiedAt: string | null;
  status: string;
  warningMessage: string;
}

export interface AuditLogEntry {
  id: number;
  action: string;
  entityType: string;
  entityId: number;
  details: string;
  createdAt: string;
}

export interface Settings {
  telegramExePath: string;
  profilesRoot: string;
  backupsRoot: string;
  databasePath: string;
  maxConcurrentLaunches: number;
  launchDelayMs: number;
  launchBatchSize: number;
  theme: "dark" | "light" | "system";
  backupWarnDays: number;
  confirmDangerous: boolean;
  hideFullPaths: boolean;
  encryptBackups: boolean;
}

export interface DashboardStats {
  totalProfiles: number;
  active: number;
  needsLogin: number;
  archived: number;
  running: number;
  noBackup: number;
  backupOutdated: number;
  proxyFailed: number;
  totalProxies: number;
  recentLaunches: LaunchHistoryEntry[];
  recentBackups: Backup[];
}

export interface LaunchResult {
  profileId: number;
  code: string;
  title: string;
  ok: boolean;
  pid: number;
  error: string;
  proxyLink: string;
}

export interface BatchProgress {
  index: number;
  total: number;
  current: LaunchResult;
  done: boolean;
}

export interface BatchBackupProgress {
  index: number;
  total: number;
  code: string;
  ok: boolean;
  error: string;
  done: boolean;
}

export interface TDataValidation {
  valid: boolean;
  workdir: string;
  tdataPath: string;
  reason: string;
  loggedIn: boolean;
  sizeBytes: number;
  fileCount: number;
}

export interface SessionFormatInfo {
  format: string;
  description: string;
  launchable: boolean;
  sizeBytes: number;
}

export interface AppInfo {
  version: string;
  secretProtectionAvailable: boolean;
  detectedTelegramExe: string;
}

export interface CreateProfileByPhoneInput {
  phone: string;
  title: string;
  tags: string[];
  proxyId: number | null;
  notes: string;
}

export interface ImportTDataInput {
  sourcePath: string;
  title: string;
  tags: string[];
  proxyId: number | null;
  notes: string;
  mode: "link" | "copy" | "move";
}

export interface ImportSessionFileInput {
  sourcePath: string;
  title: string;
  tags: string[];
  notes: string;
}

export interface UpdateProfileInput {
  title: string;
  displayName: string;
  username: string;
  phone: string;
  purpose: string;
  tags: string[];
  status: ProfileStatus;
  notes: string;
  isFavorite: boolean;
  telegramExePath: string;
}
