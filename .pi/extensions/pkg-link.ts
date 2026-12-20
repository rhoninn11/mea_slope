/**
 * Creates/refreshes symlink for optimal access to dots and sources
 */
import { homedir } from "node:os";
import path, { dirname, resolve } from "node:path";
import fs, {
	mkdirSync,
	readdirSync,
	realpathSync,
	rmdirSync,
	statSync,
} from "node:fs";
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";
import "node:process"

type LogLevel = "INFO" | "WARN" | "ERROR";
type Log = (level: LogLevel, message: string) => void;

const isDirectory = (p: string): boolean => {
	try { return statSync(p).isDirectory(); } 
	catch { return false; }
};

function initLogger(): Log {
	const workDir = process.cwd();
	const localPi = path.join(workDir, ".pi");
	if (!isDirectory(localPi)) {
		return (level, message) => {};
	}
	const logfile = path.join(localPi, "debug.log")
	let writer = fs.createWriteStream(logfile)
	// could be closed if lifetime ware more important
	return (level, message) => {
		const line = `${new Date().toISOString()} [pkg-link] ${level} ${message}\n`;
		writer.write(line)
	}
}

export default function (_pi: ExtensionAPI) {
	const piDir = resolve(homedir(), ".pi");
	const linksDir = path.join(piDir, "links")
	let logger = initLogger()
	try {rmdirSync(linksDir)} catch {}
	mkdirSync(linksDir, { recursive: true })
	
	logger("INFO", "+++ test")
	const link = (name: string, target: string) => {
		const dest = path.join(linksDir, name);
		try {
			fs.lstatSync(dest);
			fs.unlinkSync(dest);
		} catch {}
		fs.symlinkSync(target, dest);
		logger("INFO", `link |${dest}| point to |${target}|`)
	};
	const cliPath = realpathSync(process.argv[1]); 
	// <pkg>/dist/bundle/cli.js
	const pkgPath = path.join(dirname(cliPath), "..", "..");
	const mainPkg = resolve(pkgPath)

	const piPref = "pi-"
	const piPkgsDir = dirname(mainPkg);
	for (const pkgName of readdirSync(piPkgsDir)) {
		const pkgDir = resolve(piPkgsDir, pkgName);

		if (!statSync(pkgDir).isDirectory()) continue;
		if (!pkgName.startsWith(piPref)) continue;

		const linkName = pkgName.slice(piPref.length);
		try { link(linkName, pkgDir) } 
		catch { logger("ERROR", `${pkgDir} failed to link as ${linkName}`)}
	}
}
