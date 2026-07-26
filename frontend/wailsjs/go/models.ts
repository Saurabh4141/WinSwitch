export namespace models {
	
	export class PlaylistItem {
	    title: string;
	    processName: string;
	    handle: number;
	    enabled: boolean;
	    switchTabs: boolean;
	    tabCount: number;
	    tabShortcut: string;
	
	    static createFrom(source: any = {}) {
	        return new PlaylistItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.processName = source["processName"];
	        this.handle = source["handle"];
	        this.enabled = source["enabled"];
	        this.switchTabs = source["switchTabs"];
	        this.tabCount = source["tabCount"];
	        this.tabShortcut = source["tabShortcut"];
	    }
	}
	export class Settings {
	    switchInterval: number;
	    unit: string;
	    repeat: boolean;
	    playlist: PlaylistItem[];
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.switchInterval = source["switchInterval"];
	        this.unit = source["unit"];
	        this.repeat = source["repeat"];
	        this.playlist = this.convertValues(source["playlist"], PlaylistItem);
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
	export class Window {
	    handle: number;
	    title: string;
	    processName: string;
	    pid: number;
	
	    static createFrom(source: any = {}) {
	        return new Window(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.handle = source["handle"];
	        this.title = source["title"];
	        this.processName = source["processName"];
	        this.pid = source["pid"];
	    }
	}

}

export namespace scheduler {
	
	export class Snapshot {
	    status: string;
	    currentIndex: number;
	    current?: models.PlaylistItem;
	    next?: models.PlaylistItem;
	    currentTab: number;
	    currentTabTotal: number;
	    remainingSeconds: number;
	    intervalSeconds: number;
	    repeat: boolean;
	    playlistLength: number;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.currentIndex = source["currentIndex"];
	        this.current = this.convertValues(source["current"], models.PlaylistItem);
	        this.next = this.convertValues(source["next"], models.PlaylistItem);
	        this.currentTab = source["currentTab"];
	        this.currentTabTotal = source["currentTabTotal"];
	        this.remainingSeconds = source["remainingSeconds"];
	        this.intervalSeconds = source["intervalSeconds"];
	        this.repeat = source["repeat"];
	        this.playlistLength = source["playlistLength"];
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

