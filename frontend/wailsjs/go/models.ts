export namespace main {
	
	export class AppInfo {
	    version: string;
	    secretProtectionAvailable: boolean;
	    detectedTelegramExe: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.secretProtectionAvailable = source["secretProtectionAvailable"];
	        this.detectedTelegramExe = source["detectedTelegramExe"];
	    }
	}

}

export namespace models {
	
	export class AuditLog {
	    id: number;
	    action: string;
	    entityType: string;
	    entityId: number;
	    details: string;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new AuditLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.action = source["action"];
	        this.entityType = source["entityType"];
	        this.entityId = source["entityId"];
	        this.details = source["details"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Backup {
	    id: number;
	    profileId: number;
	    profileCode: string;
	    profileTitle: string;
	    backupPath: string;
	    manifestPath: string;
	    sizeBytes: number;
	    filesCount: number;
	    encrypted: boolean;
	    // Go type: time
	    createdAt: any;
	    status: string;
	    errorMessage: string;
	
	    static createFrom(source: any = {}) {
	        return new Backup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.profileId = source["profileId"];
	        this.profileCode = source["profileCode"];
	        this.profileTitle = source["profileTitle"];
	        this.backupPath = source["backupPath"];
	        this.manifestPath = source["manifestPath"];
	        this.sizeBytes = source["sizeBytes"];
	        this.filesCount = source["filesCount"];
	        this.encrypted = source["encrypted"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.status = source["status"];
	        this.errorMessage = source["errorMessage"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ChecksumFileEntry {
	    path: string;
	    size: number;
	    sha256: string;
	
	    static createFrom(source: any = {}) {
	        return new ChecksumFileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.size = source["size"];
	        this.sha256 = source["sha256"];
	    }
	}
	export class ChecksumManifest {
	    // Go type: time
	    generatedAt: any;
	    totalFiles: number;
	    totalSize: number;
	    files: ChecksumFileEntry[];
	
	    static createFrom(source: any = {}) {
	        return new ChecksumManifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.generatedAt = this.convertValues(source["generatedAt"], null);
	        this.totalFiles = source["totalFiles"];
	        this.totalSize = source["totalSize"];
	        this.files = this.convertValues(source["files"], ChecksumFileEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LaunchHistory {
	    id: number;
	    profileId: number;
	    profileCode: string;
	    profileTitle: string;
	    // Go type: time
	    launchedAt: any;
	    // Go type: time
	    closedAt?: any;
	    processId?: number;
	    workdir: string;
	    proxyId?: number;
	    result: string;
	    errorMessage: string;
	
	    static createFrom(source: any = {}) {
	        return new LaunchHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.profileId = source["profileId"];
	        this.profileCode = source["profileCode"];
	        this.profileTitle = source["profileTitle"];
	        this.launchedAt = this.convertValues(source["launchedAt"], null);
	        this.closedAt = this.convertValues(source["closedAt"], null);
	        this.processId = source["processId"];
	        this.workdir = source["workdir"];
	        this.proxyId = source["proxyId"];
	        this.result = source["result"];
	        this.errorMessage = source["errorMessage"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DashboardStats {
	    totalProfiles: number;
	    active: number;
	    needsLogin: number;
	    archived: number;
	    running: number;
	    noBackup: number;
	    backupOutdated: number;
	    proxyFailed: number;
	    totalProxies: number;
	    recentLaunches: LaunchHistory[];
	    recentBackups: Backup[];
	
	    static createFrom(source: any = {}) {
	        return new DashboardStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalProfiles = source["totalProfiles"];
	        this.active = source["active"];
	        this.needsLogin = source["needsLogin"];
	        this.archived = source["archived"];
	        this.running = source["running"];
	        this.noBackup = source["noBackup"];
	        this.backupOutdated = source["backupOutdated"];
	        this.proxyFailed = source["proxyFailed"];
	        this.totalProxies = source["totalProxies"];
	        this.recentLaunches = this.convertValues(source["recentLaunches"], LaunchHistory);
	        this.recentBackups = this.convertValues(source["recentBackups"], Backup);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Profile {
	    id: number;
	    code: string;
	    title: string;
	    displayName: string;
	    username: string;
	    phoneMask: string;
	    purpose: string;
	    tags: string[];
	    status: string;
	    providerType: string;
	    launchability: string;
	    profilePath: string;
	    tdataPath: string;
	    sessionFilePath: string;
	    telegramExePath: string;
	    proxyId?: number;
	    notes: string;
	    isFavorite: boolean;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	    // Go type: time
	    lastOpenedAt?: any;
	    // Go type: time
	    lastBackupAt?: any;
	    // Go type: time
	    checkDueAt?: any;
	    // Go type: time
	    importedAt?: any;
	    sourceNote: string;
	    proxyName: string;
	    running: boolean;
	    pid: number;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.title = source["title"];
	        this.displayName = source["displayName"];
	        this.username = source["username"];
	        this.phoneMask = source["phoneMask"];
	        this.purpose = source["purpose"];
	        this.tags = source["tags"];
	        this.status = source["status"];
	        this.providerType = source["providerType"];
	        this.launchability = source["launchability"];
	        this.profilePath = source["profilePath"];
	        this.tdataPath = source["tdataPath"];
	        this.sessionFilePath = source["sessionFilePath"];
	        this.telegramExePath = source["telegramExePath"];
	        this.proxyId = source["proxyId"];
	        this.notes = source["notes"];
	        this.isFavorite = source["isFavorite"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.lastOpenedAt = this.convertValues(source["lastOpenedAt"], null);
	        this.lastBackupAt = this.convertValues(source["lastBackupAt"], null);
	        this.checkDueAt = this.convertValues(source["checkDueAt"], null);
	        this.importedAt = this.convertValues(source["importedAt"], null);
	        this.sourceNote = source["sourceNote"];
	        this.proxyName = source["proxyName"];
	        this.running = source["running"];
	        this.pid = source["pid"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Proxy {
	    id: number;
	    name: string;
	    type: string;
	    host: string;
	    port: number;
	    username: string;
	    hasPassword: boolean;
	    hasSecret: boolean;
	    country: string;
	    city: string;
	    provider: string;
	    status: string;
	    // Go type: time
	    lastCheckedAt?: any;
	    notes: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	    assignedProfilesCount: number;
	
	    static createFrom(source: any = {}) {
	        return new Proxy(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.username = source["username"];
	        this.hasPassword = source["hasPassword"];
	        this.hasSecret = source["hasSecret"];
	        this.country = source["country"];
	        this.city = source["city"];
	        this.provider = source["provider"];
	        this.status = source["status"];
	        this.lastCheckedAt = this.convertValues(source["lastCheckedAt"], null);
	        this.notes = source["notes"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.assignedProfilesCount = source["assignedProfilesCount"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProxyInput {
	    name: string;
	    type: string;
	    host: string;
	    port: number;
	    username: string;
	    password: string;
	    secret: string;
	    country: string;
	    city: string;
	    provider: string;
	    status: string;
	    notes: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.secret = source["secret"];
	        this.country = source["country"];
	        this.city = source["city"];
	        this.provider = source["provider"];
	        this.status = source["status"];
	        this.notes = source["notes"];
	    }
	}
	export class Settings {
	    telegramExePath: string;
	    profilesRoot: string;
	    backupsRoot: string;
	    databasePath: string;
	    maxConcurrentLaunches: number;
	    launchDelayMs: number;
	    launchBatchSize: number;
	    theme: string;
	    backupWarnDays: number;
	    confirmDangerous: boolean;
	    hideFullPaths: boolean;
	    encryptBackups: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.telegramExePath = source["telegramExePath"];
	        this.profilesRoot = source["profilesRoot"];
	        this.backupsRoot = source["backupsRoot"];
	        this.databasePath = source["databasePath"];
	        this.maxConcurrentLaunches = source["maxConcurrentLaunches"];
	        this.launchDelayMs = source["launchDelayMs"];
	        this.launchBatchSize = source["launchBatchSize"];
	        this.theme = source["theme"];
	        this.backupWarnDays = source["backupWarnDays"];
	        this.confirmDangerous = source["confirmDangerous"];
	        this.hideFullPaths = source["hideFullPaths"];
	        this.encryptBackups = source["encryptBackups"];
	    }
	}
	export class TDataScan {
	    id: number;
	    profileId: number;
	    // Go type: time
	    scannedAt: any;
	    path: string;
	    exists: boolean;
	    sizeBytes: number;
	    fileCount: number;
	    // Go type: time
	    lastModifiedAt?: any;
	    status: string;
	    warningMessage: string;
	
	    static createFrom(source: any = {}) {
	        return new TDataScan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.profileId = source["profileId"];
	        this.scannedAt = this.convertValues(source["scannedAt"], null);
	        this.path = source["path"];
	        this.exists = source["exists"];
	        this.sizeBytes = source["sizeBytes"];
	        this.fileCount = source["fileCount"];
	        this.lastModifiedAt = this.convertValues(source["lastModifiedAt"], null);
	        this.status = source["status"];
	        this.warningMessage = source["warningMessage"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace services {
	
	export class BackupService {
	
	
	    static createFrom(source: any = {}) {
	        return new BackupService(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}
	export class CreateProfileByPhoneInput {
	    phone: string;
	    title: string;
	    tags: string[];
	    proxyId?: number;
	    notes: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateProfileByPhoneInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.phone = source["phone"];
	        this.title = source["title"];
	        this.tags = source["tags"];
	        this.proxyId = source["proxyId"];
	        this.notes = source["notes"];
	    }
	}
	export class ImportSessionFileInput {
	    sourcePath: string;
	    title: string;
	    tags: string[];
	    notes: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportSessionFileInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourcePath = source["sourcePath"];
	        this.title = source["title"];
	        this.tags = source["tags"];
	        this.notes = source["notes"];
	    }
	}
	export class ImportTDataInput {
	    sourcePath: string;
	    title: string;
	    tags: string[];
	    proxyId?: number;
	    notes: string;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportTDataInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourcePath = source["sourcePath"];
	        this.title = source["title"];
	        this.tags = source["tags"];
	        this.proxyId = source["proxyId"];
	        this.notes = source["notes"];
	        this.mode = source["mode"];
	    }
	}
	export class LaunchResult {
	    profileId: number;
	    code: string;
	    title: string;
	    ok: boolean;
	    pid: number;
	    error: string;
	    proxyLink: string;
	
	    static createFrom(source: any = {}) {
	        return new LaunchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.code = source["code"];
	        this.title = source["title"];
	        this.ok = source["ok"];
	        this.pid = source["pid"];
	        this.error = source["error"];
	        this.proxyLink = source["proxyLink"];
	    }
	}
	export class SessionFormatInfo {
	    format: string;
	    description: string;
	    launchable: boolean;
	    sizeBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new SessionFormatInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.description = source["description"];
	        this.launchable = source["launchable"];
	        this.sizeBytes = source["sizeBytes"];
	    }
	}
	export class TDataValidation {
	    valid: boolean;
	    workdir: string;
	    tdataPath: string;
	    reason: string;
	    loggedIn: boolean;
	    sizeBytes: number;
	    fileCount: number;
	
	    static createFrom(source: any = {}) {
	        return new TDataValidation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.valid = source["valid"];
	        this.workdir = source["workdir"];
	        this.tdataPath = source["tdataPath"];
	        this.reason = source["reason"];
	        this.loggedIn = source["loggedIn"];
	        this.sizeBytes = source["sizeBytes"];
	        this.fileCount = source["fileCount"];
	    }
	}
	export class UpdateProfileInput {
	    title: string;
	    displayName: string;
	    username: string;
	    phone: string;
	    purpose: string;
	    tags: string[];
	    status: string;
	    notes: string;
	    isFavorite: boolean;
	    telegramExePath: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateProfileInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.displayName = source["displayName"];
	        this.username = source["username"];
	        this.phone = source["phone"];
	        this.purpose = source["purpose"];
	        this.tags = source["tags"];
	        this.status = source["status"];
	        this.notes = source["notes"];
	        this.isFavorite = source["isFavorite"];
	        this.telegramExePath = source["telegramExePath"];
	    }
	}

}

