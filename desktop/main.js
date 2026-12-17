const { app, BrowserWindow, Menu, dialog, nativeTheme, screen, shell } = require("electron")
const path = require("path")
const fs = require("fs")
const net = require("net")
const http = require("http")
const { spawn } = require("child_process")

let mainWindow = null
let goProcess = null
let currentPort = null

function repoRoot() {
  return path.resolve(__dirname, "..")
}

function binaryName() {
  return process.platform === "win32" ? "tron-watcher.exe" : "tron-watcher"
}

function platformDir() {
  if (process.platform === "darwin") return "darwin"
  if (process.platform === "win32") return "win32"
  return process.platform
}

function resolveGoCommand() {
  const custom = (process.env.TRON_WATCHER_GO_BIN || "").trim()
  if (custom) {
    return { command: custom, args: [], cwd: repoRoot() }
  }

  if (app.isPackaged) {
    const binPath = path.join(process.resourcesPath, "bin", platformDir(), binaryName())
    const resourcesDir = process.resourcesPath
    return { command: binPath, args: [], cwd: resourcesDir }
  }

  return { command: "go", args: ["run", "./cmd/tron-watcher"], cwd: repoRoot() }
}

function ensureUserConfig() {
  const userDir = app.getPath("userData")
  const cfgPath = path.join(userDir, "config.yaml")
  const versionFile = path.join(userDir, "bundled-config.version")

  const bundledConfigPath = app.isPackaged
    ? path.join(process.resourcesPath, "config.yaml")
    : path.join(repoRoot(), "configs", "config.yaml")

  if (!fs.existsSync(bundledConfigPath)) {
    if (fs.existsSync(cfgPath)) return cfgPath
    throw new Error(`桌面版启动失败：缺少 config.yaml (${bundledConfigPath})`)
  }

  let bundledMtime = 0
  try {
    bundledMtime = Math.floor(fs.statSync(bundledConfigPath).mtimeMs)
  } catch (_) {
    bundledMtime = 0
  }
  let installedMtime = -1
  if (fs.existsSync(versionFile)) {
    try {
      installedMtime = parseInt(String(fs.readFileSync(versionFile, "utf8") || "-1").trim(), 10) || -1
    } catch (_) {
      installedMtime = -1
    }
  }

  const needInstall = !fs.existsSync(cfgPath) || bundledMtime > installedMtime
  if (needInstall) {
    fs.mkdirSync(userDir, { recursive: true })
    // preserve previous config by renaming to .bak on upgrade collision
    if (fs.existsSync(cfgPath) && bundledMtime > installedMtime) {
      try {
        fs.copyFileSync(cfgPath, path.join(userDir, `config.yaml.bak-${Date.now()}`))
      } catch (_) {}
    }
    fs.copyFileSync(bundledConfigPath, cfgPath)
    try {
      fs.writeFileSync(versionFile, String(bundledMtime), "utf8")
    } catch (_) {}
  }
  return cfgPath
}

function getFreePort() {
  return new Promise((resolve, reject) => {
    const server = net.createServer()
    server.on("error", reject)
    server.listen(0, "127.0.0.1", () => {
      const addr = server.address()
      const port = addr && typeof addr === "object" ? addr.port : null
      server.close(() => {
        if (!port) reject(new Error("failed to allocate port"))
        else resolve(port)
      })
    })
  })
}

function httpPing(url, timeoutMs) {
  return new Promise((resolve) => {
    const req = http.get(url, (res) => {
      res.resume()
      resolve(res.statusCode >= 200 && res.statusCode < 300)
    })
    req.on("error", () => resolve(false))
    req.setTimeout(timeoutMs, () => {
      req.destroy()
      resolve(false)
    })
  })
}

async function waitHealthz(port) {
  const deadline = Date.now() + 15000
  const url = `http://127.0.0.1:${port}/healthz`
  while (Date.now() < deadline) {
    const ok = await httpPing(url, 800)
    if (ok) return
    await new Promise((r) => setTimeout(r, 200))
  }
  throw new Error("healthz timeout")
}

async function startGoServer() {
  const port = await getFreePort()
  const cfgPath = ensureUserConfig()
  const cmd = resolveGoCommand()
  const userDir = app.getPath("userData")
  const logsDir = path.join(userDir, "logs")
  const migrationsDir = app.isPackaged
    ? path.join(process.resourcesPath, "migrations")
    : path.join(repoRoot(), "migrations")
  const templateDir = app.isPackaged
    ? path.join(process.resourcesPath, "web", "templates")
    : path.join(repoRoot(), "web", "templates")

  const env = {
    ...process.env,
    TRON_WATCHER_DESKTOP: "1",
    TRON_WATCHER_APP_MODE: "hd_wallet",
    TRON_WATCHER_WEB_LISTEN: `127.0.0.1:${port}`,
    TRON_WATCHER_CONFIG: cfgPath,
    TRON_WATCHER_BASE_DIR: app.isPackaged ? process.resourcesPath : repoRoot(),
    TRON_WATCHER_DATA_DIR: path.join(userDir, "hd_wallet"),
    TRON_WATCHER_LOG_DIR: logsDir,
    TRON_WATCHER_TEMPLATE_DIR: templateDir,
    TRON_WATCHER_MIGRATIONS_DIR: migrationsDir
  }

  goProcess = spawn(cmd.command, cmd.args, {
    cwd: cmd.cwd,
    env,
    stdio: "pipe",
    windowsHide: true
  })
  currentPort = port

  goProcess.stdout.on("data", (buf) => process.stdout.write(buf))
  goProcess.stderr.on("data", (buf) => process.stderr.write(buf))

  const server = goProcess
  server.once("exit", () => {
    if (goProcess === server) {
      goProcess = null
      currentPort = null
    }
  })

  const exited = new Promise((_, reject) => {
    server.once("exit", (code, signal) => {
      reject(new Error(`go server exited: code=${code} signal=${signal}`))
    })
  })

  await Promise.race([waitHealthz(port), exited])
  return port
}

// Reuse a server that is already running so reopening the window never spawns a second one.
async function ensureServer() {
  if (goProcess && currentPort) {
    return currentPort
  }
  return startGoServer()
}

function killGoServer() {
  if (!goProcess) return
  const pid = goProcess.pid
  const proc = goProcess
  goProcess = null
  currentPort = null

  if (process.platform === "win32") {
    try {
      spawn("taskkill", ["/pid", String(pid), "/T", "/F"], { windowsHide: true })
    } catch (_) {
      try {
        proc.kill()
      } catch (_) {}
    }
    return
  }

  try {
    proc.kill("SIGTERM")
  } catch (_) {}
}

function windowStatePath() {
  return path.join(app.getPath("userData"), "window-state.json")
}

// Restore the previous window frame, dropping off-screen coordinates from unplugged displays.
function loadWindowState() {
  const fallback = { width: 1200, height: 800 }
  let saved = null
  try {
    saved = JSON.parse(fs.readFileSync(windowStatePath(), "utf8"))
  } catch (_) {
    return fallback
  }
  if (!saved || typeof saved !== "object") return fallback

  const state = {
    width: Number.isFinite(saved.width) && saved.width > 0 ? saved.width : fallback.width,
    height: Number.isFinite(saved.height) && saved.height > 0 ? saved.height : fallback.height
  }
  if (Number.isFinite(saved.x) && Number.isFinite(saved.y)) {
    const onScreen = screen.getAllDisplays().some((display) => {
      const area = display.workArea
      return (
        saved.x < area.x + area.width &&
        saved.x + state.width > area.x &&
        saved.y < area.y + area.height &&
        saved.y + state.height > area.y
      )
    })
    if (onScreen) {
      state.x = saved.x
      state.y = saved.y
    }
  }
  return state
}

function saveWindowState(win) {
  if (!win || win.isDestroyed()) return
  try {
    fs.writeFileSync(windowStatePath(), JSON.stringify(win.getNormalBounds()), "utf8")
  } catch (_) {}
}

async function createMainWindow() {
  const port = await ensureServer()

  mainWindow = new BrowserWindow({
    ...loadWindowState(),
    minWidth: 720,
    minHeight: 560,
    show: false,
    backgroundColor: nativeTheme.shouldUseDarkColors ? "#0e1116" : "#f5f7fa",
    webPreferences: {
      nodeIntegration: false,
      contextIsolation: true
    }
  })

  mainWindow.once("ready-to-show", () => {
    if (mainWindow) mainWindow.show()
  })

  mainWindow.on("close", () => saveWindowState(mainWindow))

  mainWindow.on("closed", () => {
    mainWindow = null
  })

  await mainWindow.loadURL(`http://127.0.0.1:${port}/`)
}

function revealConfigFile() {
  try {
    const cfg = path.join(app.getPath("userData"), "config.yaml")
    if (fs.existsSync(cfg)) {
      shell.showItemInFolder(cfg)
    } else {
      shell.openPath(app.getPath("userData"))
    }
  } catch (_) {}
}

// A native menu keeps every command reachable and hides developer tooling in shipped builds.
function setupApplicationMenu() {
  const isMac = process.platform === "darwin"
  const devItems = app.isPackaged
    ? []
    : [{ type: "separator" }, { role: "toggleDevTools" }]

  const template = []

  if (isMac) {
    template.push({
      label: app.name,
      submenu: [
        { role: "about" },
        { type: "separator" },
        { label: "显示配置文件…", click: revealConfigFile },
        { type: "separator" },
        { role: "services" },
        { type: "separator" },
        { role: "hide" },
        { role: "hideOthers" },
        { role: "unhide" },
        { type: "separator" },
        { role: "quit" }
      ]
    })
  }

  template.push({
    label: "编辑",
    submenu: [
      { role: "undo" },
      { role: "redo" },
      { type: "separator" },
      { role: "cut" },
      { role: "copy" },
      { role: "paste" },
      { role: "selectAll" }
    ]
  })

  template.push({
    label: "视图",
    submenu: [{ role: "reload" }, { role: "togglefullscreen" }, ...devItems]
  })

  template.push({
    label: "窗口",
    submenu: isMac
      ? [{ role: "minimize" }, { role: "zoom" }, { type: "separator" }, { role: "front" }]
      : [{ role: "minimize" }, { role: "close" }]
  })

  template.push({
    role: "help",
    submenu: [
      {
        label: "打开接口文档",
        click: () => {
          if (currentPort) shell.openExternal(`http://127.0.0.1:${currentPort}/docs`)
        }
      }
    ]
  })

  Menu.setApplicationMenu(Menu.buildFromTemplate(template))
}

// Turn low-level failures into a message that names the cause and the place to look.
function friendlyStartupError(err) {
  const raw = err && err.message ? err.message : String(err)
  const userDir = app.getPath("userData")
  if (raw.includes("healthz timeout")) {
    return `本地服务在 15 秒内未就绪，通常是端口被占用或启动过慢。\n\n日志目录：${path.join(userDir, "logs")}`
  }
  if (raw.includes("go server exited")) {
    return `本地服务启动后立即退出（${raw}），常见原因是 config.yaml 配置有误。\n\n配置文件：${path.join(userDir, "config.yaml")}`
  }
  return raw
}

function setupSingleInstance() {
  const got = app.requestSingleInstanceLock()
  if (!got) {
    app.quit()
    return false
  }
  app.on("second-instance", () => {
    if (mainWindow) {
      if (mainWindow.isMinimized()) mainWindow.restore()
      mainWindow.focus()
    }
  })
  return true
}

app.on("before-quit", () => {
  killGoServer()
})

app.on("window-all-closed", () => {
  if (process.platform !== "darwin") app.quit()
})

// With no open window, clicking the Dock icon must bring the app back.
app.on("activate", () => {
  if (BrowserWindow.getAllWindows().length > 0) {
    if (mainWindow) mainWindow.focus()
    return
  }
  startMainWindow()
})

app.whenReady().then(() => {
  if (!setupSingleInstance()) return
  setupApplicationMenu()
  startMainWindow()
})

async function startMainWindow() {
  try {
    await createMainWindow()
  } catch (err) {
    dialog.showErrorBox("Meee 启动失败", friendlyStartupError(err))
    killGoServer()
    app.quit()
  }
}
