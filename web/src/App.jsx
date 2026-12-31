import { useEffect, useState } from 'react'
import {
  Activity,
  Archive,
  ArrowLeft,
  Clock,
  Cloud,
  Copy,
  Cpu,
  Database,
  Edit3,
  Eye,
  EyeOff,
  FilePlus,
  FolderOpen,
  FolderPlus,
  Globe,
  HardDrive,
  Home,
  KeyRound,
  Loader2,
  Lock,
  LogOut,
  Mail,
  Move,
  RefreshCw,
  RotateCcw,
  Search,
  Server,
  Settings,
  Shield,
  Terminal,
  Trash2,
  Upload,
  UserPlus,
  Users,
  X,
} from 'lucide-react'

const navGroups = [
  {
    title: 'HOSTING',
    items: [
      { id: 'overview', label: 'Dashboard', icon: Activity },
      { id: 'websites', label: 'Websites', icon: Globe },
      { id: 'apps', label: 'App Runtimes', icon: Terminal },
      { id: 'databases', label: 'Databases (Multi-DB)', icon: Database },
      { id: 'files', label: 'File Manager & FTP', icon: FolderOpen },
      { id: 'backups', label: 'Backup & Restore', icon: Archive },
    ],
  },
  {
    title: 'SYSTEM',
    items: [
      { id: 'services', label: 'Services & PHP', icon: Settings },
      { id: 'ssl', label: 'SSL Certificates', icon: Lock },
      { id: 'dns', label: 'PowerDNS', icon: Server },
      { id: 'firewall', label: 'Firewall', icon: Shield },
      { id: 'email', label: 'SMTP Relay', icon: Mail },
    ],
  },
  {
    title: 'ACCOUNT',
    items: [{ id: 'users', label: 'Users & ACLs', icon: Users }],
  },
]

const allNavItems = navGroups.flatMap((g) => g.items)

export default function App() {
  const [loading, setLoading] = useState(true)
  const [needsSetup, setNeedsSetup] = useState(false)
  const [user, setUser] = useState(null)
  const [active, setActive] = useState('overview')
  const [menuQuery, setMenuQuery] = useState('')
  const [sysInfo, setSysInfo] = useState(null)
  const [insights, setInsights] = useState({ users: 0, websites: 0, databases: 0, apps: 0, firewall_rules: 0 })
  const [agentError, setAgentError] = useState('')

  const [usersList, setUsersList] = useState([])
  const [websites, setWebsites] = useState([])
  const [appsList, setAppsList] = useState([])
  const [dbList, setDbList] = useState([])
  const [filesList, setFilesList] = useState([])
  const [phpVersions, setPhpVersions] = useState([])
  const [servicesList, setServicesList] = useState([])
  const [fwRules, setFwRules] = useState([])

  // Auth & User Creation
  const [username, setUsername] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [authError, setAuthError] = useState('')
  const [newUserName, setNewUserName] = useState('')
  const [newUserEmail, setNewUserEmail] = useState('')
  const [newUserPass, setNewUserPass] = useState('')
  const [newUserRole, setNewUserRole] = useState('user')
  const [userMsg, setUserMsg] = useState('')

  // Website & SSL
  const [siteDomain, setSiteDomain] = useState('')
  const [siteEngine, setSiteEngine] = useState('nginx')
  const [siteRuntime, setSiteRuntime] = useState('php')
  const [siteRuntimeVer, setSiteRuntimeVer] = useState('8.3')
  const [siteProxyPort, setSiteProxyPort] = useState('3000')
  const [siteMsg, setSiteMsg] = useState('')
  const [siteSearch, setSiteSearch] = useState('')
  const [showCreateSite, setShowCreateSite] = useState(false)
  const [managedSite, setManagedSite] = useState(null)
  const [siteTab, setSiteTab] = useState('overview') // overview | ssl | config
  const [sslEmail, setSslEmail] = useState('')
  const [sslAutoRenew, setSslAutoRenew] = useState(true)
  const [sslCertPEM, setSslCertPEM] = useState('')
  const [sslKeyPEM, setSslKeyPEM] = useState('')
  const [sslCABundle, setSslCABundle] = useState('')
  const [sslMsg, setSslMsg] = useState('')
  const [panelSslStatus, setPanelSslStatus] = useState({ enabled: false, domain: '' })
  const [panelSslDomain, setPanelSslDomain] = useState('')
  const [panelSslEmail, setPanelSslEmail] = useState('')
  const [panelSslMsg, setPanelSslMsg] = useState('')
  const [sslTargetDomain, setSslTargetDomain] = useState('')
  const [siteGitURL, setSiteGitURL] = useState('')
  const [laravelVer, setLaravelVer] = useState('13.x')
  const [siteAppMsg, setSiteAppMsg] = useState('')

  // Services & PHP
  const [svcMsg, setSvcMsg] = useState('')
  const [serverTz, setServerTz] = useState('Asia/Jakarta')
  const [serverTzCustom, setServerTzCustom] = useState('')
  const [serverTimeNow, setServerTimeNow] = useState('')
  const [serverActiveTz, setServerActiveTz] = useState('')
  const [serverNtp, setServerNtp] = useState(true)
  const [switchConfirm, setSwitchConfirm] = useState(null) // { from, to }
  const [phpCfgVer, setPhpCfgVer] = useState('8.3')
  const [phpMem, setPhpMem] = useState('256M')
  const [phpUpload, setPhpUpload] = useState('64M')
  const [phpPost, setPhpPost] = useState('64M')
  const [phpExec, setPhpExec] = useState('60')
  const [phpVars, setPhpVars] = useState('3000')
  const [phpMsg, setPhpMsg] = useState('')

  // Apps
  const [appWebsiteId, setAppWebsiteId] = useState('')
  const [appName, setAppName] = useState('')
  const [appRuntime, setAppRuntime] = useState('nodejs')
  const [appWorkDir, setAppWorkDir] = useState('')
  const [appStartCmd, setAppStartCmd] = useState('/usr/bin/node server.js')
  const [appPort, setAppPort] = useState('3001')
  const [appMsg, setAppMsg] = useState('')
  const [appErr, setAppErr] = useState(false)

  // Databases
  const [dbEngine, setDbEngine] = useState('mariadb')
  const [dbName, setDbName] = useState('')
  const [dbUser, setDbUser] = useState('')
  const [dbUserTouched, setDbUserTouched] = useState(false)
  const [dbPass, setDbPass] = useState('')
  const [showDbPass, setShowDbPass] = useState(false)
  const [dbRemoteHost, setDbRemoteHost] = useState('%')
  const [dbMsg, setDbMsg] = useState('')
  const [showAdminer, setShowAdminer] = useState(false)

  // File Manager & FTP
  const [filePath, setFilePath] = useState('')
  const [fileMsg, setFileMsg] = useState('')
  const [selectedFiles, setSelectedFiles] = useState([])
  const [editingFile, setEditingFile] = useState(null)
  const [showUploadModal, setShowUploadModal] = useState(false)
  const [dbPassModal, setDbPassModal] = useState(null)
  const [dbNewPassInput, setDbNewPassInput] = useState('')
  const [uploadQueue, setUploadQueue] = useState([])
  const [uploadNotice, setUploadNotice] = useState('')
  const [isUploading, setIsUploading] = useState(false)
  const [extractModal, setExtractModal] = useState(null)
  const [filesRefreshing, setFilesRefreshing] = useState(false)
  const [moveCopyModal, setMoveCopyModal] = useState(null)
  const [ftpUser, setFtpUser] = useState('')
  const [ftpSubDir, setFtpSubDir] = useState('')
  const [ftpPass, setFtpPass] = useState('')
  const [ftpMsg, setFtpMsg] = useState('')

  // Backup & Restore + Google Drive + Scheduler
  const [backupsList, setBackupsList] = useState([])
  const [backupSchedules, setBackupSchedules] = useState([])
  const [backupSubTab, setBackupSubTab] = useState('backups')
  const [backupDomain, setBackupDomain] = useState('')
  const [backupFilterDomain, setBackupFilterDomain] = useState('')
  const [backupScope, setBackupScope] = useState('full')
  const [backupDest, setBackupDest] = useState('local')
  const [backupDBName, setBackupDBName] = useState('')
  const [backupMsg, setBackupMsg] = useState('')
  const [gdriveStatus, setGdriveStatus] = useState({ configured: false, connected: false, client_id: '', folder: 'NusaPanel Backups' })
  const [gdriveClientId, setGdriveClientId] = useState('')
  const [gdriveClientSecret, setGdriveClientSecret] = useState('')
  const [schedDomain, setSchedDomain] = useState('')
  const [schedEnabled, setSchedEnabled] = useState(true)
  const [schedFreq, setSchedFreq] = useState('daily')
  const [schedScope, setSchedScope] = useState('full')
  const [schedDest, setSchedDest] = useState('local')
  const [schedKeepLocal, setSchedKeepLocal] = useState(5)
  const [schedKeepCloud, setSchedKeepCloud] = useState(5)

  // DNS
  const [dnsDomain, setDnsDomain] = useState('')
  const [dnsNs, setDnsNs] = useState('ns1.example.com')
  const [recName, setRecName] = useState('@')
  const [recType, setRecType] = useState('A')
  const [recContent, setRecContent] = useState('')
  const [dnsMsg, setDnsMsg] = useState('')

  // Firewall
  const [fwBackend, setFwBackend] = useState('firewalld')
  const [fwPort, setFwPort] = useState('80')
  const [fwProto, setFwProto] = useState('tcp')
  const [fwIP, setFwIP] = useState('')
  const [fwMsg, setFwMsg] = useState('')

  // Intrusion Log, Auto-Ban & Whitelist
  const [secLogs, setSecLogs] = useState([])
  const [ipBans, setIpBans] = useState([])
  const [ipWhitelist, setIpWhitelist] = useState([])
  const [yourIP, setYourIP] = useState('')
  const [wlIP, setWlIP] = useState('')
  const [wlNote, setWlNote] = useState('')
  const [banIPInput, setBanIPInput] = useState('')
  const [banReason, setBanReason] = useState('')
  const [banPerm, setBanPerm] = useState(false)
  const [topCountries, setTopCountries] = useState([])
  const [geoCfg, setGeoCfg] = useState({ enabled: false, mode: 'whitelist', countries: ['ID', 'SG', 'MY'] })
  const [geoStatus, setGeoStatus] = useState({ mmdb_ready: false, size_mb: '0.00' })
  const [geoCountriesInput, setGeoCountriesInput] = useState('ID,SG,MY')
  const [aiCfg, setAiCfg] = useState({ provider: 'openrouter', account_id: '', model: 'meta-llama/llama-3.3-70b-instruct:free', has_api_key: false })
  const [aiApiKeyInput, setAiApiKeyInput] = useState('')
  const [aiAnalysis, setAiAnalysis] = useState('')
  const [aiError, setAiError] = useState('')
  const [aiStructured, setAiStructured] = useState(null)
  const [attackSummary, setAttackSummary] = useState([])

  // SMTP
  const [smtpHost, setSmtpHost] = useState('')
  const [smtpPort, setSmtpPort] = useState('587')
  const [smtpUser, setSmtpUser] = useState('')
  const [smtpPass, setSmtpPass] = useState('')
  const [smtpFrom, setSmtpFrom] = useState('')
  const [smtpTestTo, setSmtpTestTo] = useState('')
  const [smtpMsg, setSmtpMsg] = useState('')

  // Firewall Profile Modal
  const [showFwProfileModal, setShowFwProfileModal] = useState(false)
  const [fwAdminIP, setFwAdminIP] = useState('')

  // Wizard & Busy
  const [showWizard, setShowWizard] = useState(false)
  const [wizardSelected, setWizardSelected] = useState(['nginx', 'php8.3', 'mariadb', 'adminer', 'firewalld'])
  const [wizardRunning, setWizardRunning] = useState(false)
  const [wizardLogs, setWizardLogs] = useState(() => {
    try {
      const saved = localStorage.getItem('nusapanel_wizard_logs')
      return saved ? JSON.parse(saved) : []
    } catch {
      return []
    }
  })
  const [busyKey, setBusyKey] = useState('')
  const [siteAutoDB, setSiteAutoDB] = useState(false)
  const [siteAutoApp, setSiteAutoApp] = useState('')
  const [siteOwnerId, setSiteOwnerId] = useState('')
  const [siteQuotaStorageMB, setSiteQuotaStorageMB] = useState(0)
  const [siteQuotaBWGB, setSiteQuotaBWGB] = useState(0)
  const [siteLimitRAMMB, setSiteLimitRAMMB] = useState(0)
  const [siteLimitCPUPct, setSiteLimitCPUPct] = useState(0)
  const [siteUsage, setSiteUsage] = useState(null)
  const [editLimits, setEditLimits] = useState({ quota_storage_mb: 0, quota_bw_gb: 0, limit_ram_mb: 0, limit_cpu_pct: 0 })
  const [siteResultModal, setSiteResultModal] = useState(null)

  // Domain Access Control (Multi-User)
  const [membersModalDomain, setMembersModalDomain] = useState('')
  const [websiteMembers, setWebsiteMembers] = useState([])
  const [newMemberUsername, setNewMemberUsername] = useState('')
  const [newMemberRole, setNewMemberRole] = useState('editor')
  const [memberMsg, setMemberMsg] = useState('')

  // Self Password & Modern UI Modals / Toasts
  const [showPassModal, setShowPassModal] = useState(false)
  const [oldSelfPass, setOldSelfPass] = useState('')
  const [newSelfPass, setNewSelfPass] = useState('')
  const [selfPassMsg, setSelfPassMsg] = useState('')
  const [toasts, setToasts] = useState([])
  const [uiDialog, setUiDialog] = useState(null)
  const [uiDialogInput, setUiDialogInput] = useState('')

  // PHP Extensions
  const [phpExts, setPhpExts] = useState([])
  const [phpExtSearch, setPhpExtSearch] = useState('')
  const [phpExtMsg, setPhpExtMsg] = useState('')
  const [panelUpdateInfo, setPanelUpdateInfo] = useState(null)

  // Login Security & Forgot Password
  const [showPass, setShowPass] = useState(false)
  const [loginOpts, setLoginOpts] = useState({ captcha_mode: 'off', site_key: '', challenge_id: '', question: '' })
  const [captchaToken, setCaptchaToken] = useState('')
  const [forgotStep, setForgotStep] = useState('')
  const [forgotEmail, setForgotEmail] = useState('')
  const [resetCode, setResetCode] = useState('')
  const [resetNewPass, setResetNewPass] = useState('')
  const [authNotice, setAuthNotice] = useState('')
  const [secCaptchaMode, setSecCaptchaMode] = useState('off')
  const [secSiteKey, setSecSiteKey] = useState('')
  const [secSecretKey, setSecSecretKey] = useState('')
  const [secHasSecret, setSecHasSecret] = useState(false)
  const [secMsg, setSecMsg] = useState('')

  async function apiFetch(url, options) {
    const res = await fetch(url, options)
    if (res.status === 401) setUser(null)
    return res
  }

  async function withBusy(key, fn) {
    if (busyKey) return
    setBusyKey(key)
    try {
      await fn()
    } finally {
      setBusyKey('')
    }
  }

  useEffect(() => {
    bootstrap()
  }, [])

  async function bootstrap() {
    setLoading(true)
    try {
      const setupRes = await fetch('/api/v1/setup/status')
      const setupData = await setupRes.json()
      if (setupData.needs_setup) {
        setNeedsSetup(true)
        setLoading(false)
        return
      }
      const meRes = await fetch('/api/v1/auth/me')
      if (meRes.ok) {
        const meData = await meRes.json()
        setUser(meData.user)
        loadSystemInfo()
        loadInsights()
        checkNeedsServiceWizard()
      } else {
        loadLoginOptions()
      }
    } finally {
      setLoading(false)
    }
  }

  async function loadLoginOptions() {
    try {
      const res = await fetch('/api/v1/auth/login-options')
      if (res.ok) {
        const d = await res.json()
        setLoginOpts(d)
        setCaptchaToken('')
      }
    } catch {
      // ignore
    }
  }

  async function loadLoginSecurity() {
    const res = await apiFetch('/api/v1/security/login-settings')
    if (res.ok) {
      const d = await res.json()
      setSecCaptchaMode(d.captcha_mode || 'off')
      setSecSiteKey(d.site_key || '')
      setSecHasSecret(!!d.has_secret)
      setSecSecretKey('')
    }
  }

  async function loadSystemInfo() {
    try {
      const res = await apiFetch('/api/v1/system/info')
      const data = await res.json()
      if (!res.ok) throw new Error(data.error || 'Agent offline')
      setSysInfo(data)
      setAgentError('')
    } catch (err) {
      setAgentError(err.message)
    }
  }

  async function loadInsights() {
    const res = await apiFetch('/api/v1/insights')
    if (res.ok) setInsights(await res.json())
  }

  async function checkNeedsServiceWizard() {
    try {
      const [svcRes, phpRes] = await Promise.all([apiFetch('/api/v1/services'), apiFetch('/api/v1/php/versions')])
      if (!svcRes.ok || !phpRes.ok) return
      const svcs = (await svcRes.json()).services || []
      const phps = (await phpRes.json()).versions || []
      setServicesList(svcs)
      setPhpVersions(phps)
      const hasWeb = svcs.some((s) => (s.id === 'nginx' || s.id === 'apache2' || s.id === 'httpd') && s.installed)
      if (!hasWeb && phps.length === 0) setShowWizard(true)
    } catch {}
  }

  async function loadUsers() {
    const res = await apiFetch('/api/v1/users')
    if (res.ok) setUsersList((await res.json()).users || [])
  }
  async function loadWebsites() {
    const res = await apiFetch('/api/v1/websites')
    if (res.ok) setWebsites((await res.json()).websites || [])
  }
  async function loadPanelSslStatus() {
    const res = await apiFetch('/api/v1/panel/ssl')
    if (res.ok) {
      const d = await res.json()
      setPanelSslStatus(d)
      if (d.domain && !panelSslDomain) setPanelSslDomain(d.domain)
    }
  }
  async function loadPhpVersions() {
    const res = await apiFetch('/api/v1/php/versions')
    if (res.ok) setPhpVersions((await res.json()).versions || [])
  }
  async function loadServices() {
    const res = await apiFetch('/api/v1/services')
    if (res.ok) setServicesList((await res.json()).services || [])
    if (user?.role === 'superadmin') loadServerTimezone()
  }

  const POPULAR_TIMEZONES = [
    { id: 'Asia/Jakarta', label: 'Asia/Jakarta — WIB (Jakarta, Sumatra, Jawa)' },
    { id: 'Asia/Makassar', label: 'Asia/Makassar — WITA (Bali, Makassar, Kalimantan)' },
    { id: 'Asia/Jayapura', label: 'Asia/Jayapura — WIT (Papua, Maluku)' },
    { id: 'Asia/Singapore', label: 'Asia/Singapore — SGT (Singapura)' },
    { id: 'Asia/Kuala_Lumpur', label: 'Asia/Kuala_Lumpur — MYT (Malaysia)' },
    { id: 'Asia/Bangkok', label: 'Asia/Bangkok — ICT (Thailand)' },
    { id: 'Asia/Tokyo', label: 'Asia/Tokyo — JST (Jepang)' },
    { id: 'UTC', label: 'UTC — Universal Coordinated Time' },
    { id: 'Europe/London', label: 'Europe/London — GMT/BST (Inggris)' },
    { id: 'America/New_York', label: 'America/New_York — EST/EDT (AS Timur)' },
  ]

  async function loadServerTimezone() {
    const res = await apiFetch('/api/v1/system/timezone')
    if (res.ok) {
      const data = await res.json()
      const tz = data.timezone || 'UTC'
      setServerActiveTz(tz)
      setServerTimeNow(data.server_time || '')
      setServerNtp(Boolean(data.ntp))
      if (POPULAR_TIMEZONES.some((t) => t.id === tz)) {
        setServerTz(tz)
        setServerTzCustom('')
      } else {
        setServerTz('__custom__')
        setServerTzCustom(tz)
      }
    }
  }

  async function handleSaveTimezone(e) {
    e.preventDefault()
    const targetTz = serverTz === '__custom__' ? serverTzCustom.trim() : serverTz
    if (!targetTz) return pushToast('error', 'Masukkan nama zona waktu IANA (mis. Asia/Jakarta)')
    await withBusy('sys.timezone', async () => {
      const res = await apiFetch('/api/v1/system/timezone', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ timezone: targetTz, ntp: serverNtp }),
      })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal mengatur zona waktu server')
      setServerActiveTz(data.timezone || targetTz)
      setServerTimeNow(data.server_time || '')
      setServerNtp(Boolean(data.ntp))
      pushToast('success', `Zona waktu server diubah ke ${data.timezone || targetTz}`)
    })
  }
  async function loadPhpConfig(ver = phpCfgVer) {
    const res = await apiFetch(`/api/v1/php/config?version=${encodeURIComponent(ver)}`)
    if (res.ok) {
      const d = await res.json()
      setPhpMem(d.memory_limit || '256M')
      setPhpUpload(d.upload_max_filesize || '64M')
      setPhpPost(d.post_max_size || '64M')
      setPhpExec(String(d.max_execution_time || 60))
      setPhpVars(String(d.max_input_vars || 3000))
    }
  }
  async function loadPhpExtensions(ver = phpCfgVer) {
    const res = await apiFetch(`/api/v1/php/extensions?version=${encodeURIComponent(ver)}`)
    if (res.ok) {
      const d = await res.json()
      setPhpExts(d.extensions || [])
    }
  }
  async function loadApps() {
    const res = await apiFetch('/api/v1/apps')
    if (res.ok) setAppsList((await res.json()).apps || [])
  }
  async function loadDatabases() {
    const res = await apiFetch('/api/v1/databases')
    if (res.ok) setDbList((await res.json()).databases || [])
  }
  async function loadBackups(dom = '') {
    try {
      const q = dom ? `?domain=${encodeURIComponent(dom)}` : ''
      const res = await apiFetch(`/api/v1/backups${q}`)
      if (res.ok) {
        const d = await res.json()
        setBackupsList(d.backups || [])
      }
    } catch {}
  }

  async function loadBackupSchedules() {
    try {
      const res = await apiFetch('/api/v1/backups/schedules')
      if (res.ok) {
        const d = await res.json()
        setBackupSchedules(d.schedules || [])
      }
    } catch {}
  }

  async function loadGDriveStatus() {
    try {
      const res = await apiFetch('/api/v1/backups/gdrive')
      if (res.ok) {
        const d = await res.json()
        setGdriveStatus(d)
        if (d.client_id && !gdriveClientId) setGdriveClientId(d.client_id)
      }
    } catch {}
  }

  useEffect(() => {
    const onMsg = (ev) => {
      if (ev.data === 'nusapanel-gdrive-connected') {
        loadGDriveStatus()
        setBackupMsg('✅ Google Drive berhasil terhubung ke NusaPanel!')
      }
    }
    window.addEventListener('message', onMsg)
    return () => window.removeEventListener('message', onMsg)
  }, [])

  async function loadIntrusionData() {
    try {
      const res = await apiFetch('/api/v1/security/intrusion')
      if (res.ok) {
        const d = await res.json()
        setSecLogs(d.logs || [])
        setIpBans(d.bans || [])
        setIpWhitelist(d.whitelist || [])
        setTopCountries(d.top_countries || [])
        setAttackSummary(d.attack_summary || [])
        if (d.geoip_config) {
          setGeoCfg(d.geoip_config)
          setGeoCountriesInput((d.geoip_config.countries || []).join(','))
        }
        if (d.geoip_status) setGeoStatus(d.geoip_status)
        if (d.your_ip) setYourIP(d.your_ip)
      }
      const aiRes = await apiFetch('/api/v1/security/ai-config')
      if (aiRes.ok) {
        setAiCfg(await aiRes.json())
      }
    } catch {}
  }

  async function handleQuickBanIP(ip, reason, permanent = false) {
    const cleanIP = String(ip || '').trim()
    if (!cleanIP) return
    await withBusy(`qban.${cleanIP}`, async () => {
      const res = await apiFetch('/api/v1/security/ban', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ip: cleanIP, reason: reason || 'Diblokir dari Analisa Keamanan', permanent, hours: 2 }),
      })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal memblokir IP')
      pushToast('success', `IP ${cleanIP} diblokir (${permanent ? 'Permanen' : '2 Jam'})`)
      loadIntrusionData()
    })
  }

  async function handleSaveGeoIP(e) {
    e.preventDefault()
    const countries = geoCountriesInput.split(',').map((s) => s.trim().toUpperCase()).filter((s) => s.length === 2)
    await withBusy('geoip.save', async () => {
      const res = await apiFetch('/api/v1/security/geoip', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ enabled: geoCfg.enabled, mode: geoCfg.mode, countries }),
      })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal menyimpan aturan GeoIP')
      pushToast('success', 'Aturan GeoIP Negara berhasil disimpan')
      loadIntrusionData()
    })
  }

  async function handleUpdateGeoDB() {
    await withBusy('geoip.db', async () => {
      const res = await apiFetch('/api/v1/security/geoip/update-db', { method: 'POST' })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal mengunduh DB-IP Lite')
      pushToast('success', 'Database GeoIP DB-IP Lite berhasil diperbarui!')
      loadIntrusionData()
    })
  }

  async function handleSaveAIConfig(e) {
    e.preventDefault()
    await withBusy('ai.save', async () => {
      const res = await apiFetch('/api/v1/security/ai-config', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          provider: aiCfg.provider,
          account_id: aiCfg.account_id,
          model: aiCfg.model,
          api_key: aiApiKeyInput,
        }),
      })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal menyimpan konfigurasi AI')
      setAiApiKeyInput('')
      pushToast('success', 'Konfigurasi AI Security Advisor tersimpan')
      loadIntrusionData()
    })
  }

  async function handleRunAIAnalyze() {
    await withBusy('ai.analyze', async () => {
      setAiAnalysis('')
      setAiError('')
      setAiStructured(null)
      try {
        const res = await apiFetch('/api/v1/security/ai-analyze', { method: 'POST' })
        let data = {}
        try { data = await res.json() } catch {}
        if (!res.ok) {
          const msg = data.error || `Analisa AI gagal (HTTP ${res.status})`
          setAiError(msg)
          return pushToast('error', msg)
        }
        setAiAnalysis(data.analysis || '')
        const st = data.structured
        if (st && (st.summary || (Array.isArray(st.rows) && st.rows.length > 0))) {
          setAiStructured(st)
        } else {
          setAiStructured(null)
          if (!data.analysis) setAiError('AI mengembalikan respons kosong.')
        }
        pushToast('success', `Analisa selesai (${data.model})`)
      } catch (err) {
        const msg = 'Gagal menghubungi server: ' + (err?.message || 'timeout')
        setAiError(msg)
        pushToast('error', msg)
      }
    })
  }

  async function handleUnbanIP(ip) {
    await withBusy(`unban.${ip}`, async () => {
      const res = await apiFetch('/api/v1/security/unban', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ip }),
      })
      if (res.ok) {
        pushToast('success', `Blokir IP ${ip} dilepas`)
        loadIntrusionData()
      }
    })
  }

  async function handleManualBanIP(e) {
    e.preventDefault()
    if (!banIPInput.trim()) return
    await withBusy('ban.add', async () => {
      const res = await apiFetch('/api/v1/security/ban', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ip: banIPInput.trim(), reason: banReason.trim(), permanent: banPerm, hours: 2 }),
      })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal memblokir IP')
      setBanIPInput('')
      setBanReason('')
      pushToast('success', `IP ${banIPInput.trim()} diblokir`)
      loadIntrusionData()
    })
  }

  async function handleAddWhitelist(ipVal, noteVal) {
    const target = (ipVal || wlIP).trim()
    if (!target) return
    await withBusy('wl.add', async () => {
      const res = await apiFetch('/api/v1/security/whitelist', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ip: target, note: (noteVal ?? wlNote).trim() || 'Admin/Trusted IP' }),
      })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal menambah whitelist')
      if (!ipVal) { setWlIP(''); setWlNote('') }
      pushToast('success', `IP ${target} ditambahkan ke Whitelist (kebal Auto-Ban)`)
      loadIntrusionData()
    })
  }

  async function handleRemoveWhitelist(ip) {
    await withBusy(`wl.del.${ip}`, async () => {
      const res = await apiFetch('/api/v1/security/whitelist', {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ip }),
      })
      if (res.ok) {
        pushToast('success', `IP ${ip} dihapus dari Whitelist`)
        loadIntrusionData()
      }
    })
  }

  async function loadFirewallRules() {
    const res = await apiFetch('/api/v1/firewall/rules')
    if (res.ok) setFwRules((await res.json()).rules || [])
  }
  async function loadSmtp() {
    const res = await apiFetch('/api/v1/notify/smtp')
    if (res.ok) {
      const d = await res.json()
      setSmtpHost(d.host || '')
      setSmtpPort(String(d.port || 587))
      setSmtpUser(d.username || '')
      setSmtpFrom(d.from || '')
    }
  }
  async function loadFiles(p = filePath, showFeedback = false) {
    setFilesRefreshing(true)
    setFileMsg('')
    setFilePath(p)
    setSelectedFiles([])
    try {
      const res = await apiFetch(`/api/v1/files?path=${encodeURIComponent(p)}`)
      const data = await res.json()
      if (!res.ok) {
        setFileMsg(data.error || 'Gagal membaca direktori')
        setFilesList([])
        return
      }
      setFilesList(data.entries || [])
      if (showFeedback) pushToast('success', 'Daftar file diperbarui')
    } finally {
      setFilesRefreshing(false)
    }
  }

  useEffect(() => {
    if (!user) return
    if (active === 'overview') {
      loadSystemInfo()
      loadInsights()
    }
    if (active === 'users') loadUsers()
    if (active === 'websites' || active === 'ssl') {
      loadWebsites()
      if (user?.role === 'superadmin') loadUsers()
      if (active === 'ssl') loadPanelSslStatus()
    }
    if (active === 'services') {
      loadPhpVersions()
      loadServices()
      loadPhpConfig(phpCfgVer)
      loadPhpExtensions(phpCfgVer)
    }
    if (active === 'apps') loadApps()
    if (active === 'databases') {
      loadDatabases()
      if (!dbPass) setDbPass(genStrongDbPass())
    }
    if (active === 'files') loadFiles()
    if (active === 'backups') {
      loadWebsites()
      loadDatabases()
      loadBackups(backupFilterDomain)
      loadBackupSchedules()
      loadGDriveStatus()
    }
    if (active === 'firewall') {
      loadFirewallRules()
      loadServices()
      loadIntrusionData()
    }
    if (active === 'email') {
      loadSmtp()
      loadLoginSecurity()
    }
  }, [user, active])

  // Auth handlers
  async function handleSetup(e) {
    e.preventDefault()
    setAuthError('')
    const res = await fetch('/api/v1/setup/init', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, email, password }),
    })
    const data = await res.json()
    if (!res.ok) return setAuthError(data.error || 'Setup failed')
    setNeedsSetup(false)
    setPassword('')
  }

  async function handleLogin(e) {
    e.preventDefault()
    setAuthError('')
    setAuthNotice('')
    const res = await fetch('/api/v1/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        username,
        password,
        captcha_id: loginOpts.challenge_id || '',
        captcha_token: captchaToken,
      }),
    })
    const data = await res.json()
    if (!res.ok) {
      loadLoginOptions()
      return setAuthError(data.error || 'Login failed')
    }
    setUser(data.user)
    setPassword('')
    setCaptchaToken('')
    loadSystemInfo()
    loadInsights()
    checkNeedsServiceWizard()
  }

  async function handleForgotPassword(e) {
    e.preventDefault()
    setAuthError('')
    setAuthNotice('')
    const res = await fetch('/api/v1/auth/forgot-password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email: forgotEmail }),
    })
    const data = await res.json()
    if (!res.ok) return setAuthError(data.error || 'Gagal mengirim kode reset')
    setAuthNotice(data.message || 'Kode reset terkirim ke email Anda.')
    setForgotStep('reset')
  }

  async function handleResetPassword(e) {
    e.preventDefault()
    setAuthError('')
    setAuthNotice('')
    const res = await fetch('/api/v1/auth/reset-password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email: forgotEmail, code: resetCode, new_password: resetNewPass }),
    })
    const data = await res.json()
    if (!res.ok) return setAuthError(data.error || 'Gagal reset password')
    setAuthNotice(data.message || 'Password diperbarui. Silakan login.')
    setForgotStep('')
    setResetCode('')
    setResetNewPass('')
  }

  async function handleSaveLoginSecurity(e) {
    e.preventDefault()
    await withBusy('sec.login', async () => {
      setSecMsg('')
      const res = await apiFetch('/api/v1/security/login-settings', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          captcha_mode: secCaptchaMode,
          site_key: secSiteKey,
          secret_key: secSecretKey,
        }),
      })
      const data = await res.json()
      setSecMsg(res.ok ? `Keamanan Login diperbarui (CAPTCHA: ${secCaptchaMode})` : (data.error || 'Gagal menyimpan pengaturan'))
      loadLoginSecurity()
      loadLoginOptions()
    })
  }

  async function handleLogout() {
    await fetch('/api/v1/auth/logout', { method: 'POST' })
    setUser(null)
  }

  async function handleCreateUser(e) {
    e.preventDefault()
    await withBusy('user.create', async () => {
      setUserMsg('')
      const res = await apiFetch('/api/v1/users', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: newUserName, email: newUserEmail, password: newUserPass, role: newUserRole }),
      })
      const data = await res.json()
      if (!res.ok) return setUserMsg(data.error || 'Gagal membuat user')
      setNewUserName('')
      setNewUserEmail('')
      setNewUserPass('')
      setUserMsg(`User ${data.user.username} (${data.user.role}) berhasil ditambahkan`)
      loadUsers()
      loadInsights()
    })
  }

  function generateSiteDbCreds(domain) {
    const clean = String(domain || 'site').toLowerCase().replace(/^www\./, '').replace(/[^a-z0-9]/g, '').slice(0, 10) || 'site'
    const randBytes = new Uint8Array(6)
    if (window.crypto?.getRandomValues) window.crypto.getRandomValues(randBytes)
    const suffix = Array.from(randBytes.slice(0, 2)).map((b) => b.toString(16).padStart(2, '0')).join('')
    const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%'
    const passBytes = new Uint8Array(16)
    if (window.crypto?.getRandomValues) window.crypto.getRandomValues(passBytes)
    const dbPass = Array.from(passBytes).map((b) => chars[b % chars.length]).join('')
    return {
      dbName: `db_${clean}_${suffix}`,
      dbUser: `usr_${clean}_${suffix}`,
      dbPass,
    }
  }

  // Website handlers
  function pushToast(type, message) {
    const id = Date.now() + Math.random()
    setToasts((prev) => [...prev.slice(-3), { id, type, message }])
    setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id))
    }, 4200)
  }

  function askConfirm(title, message, danger = true) {
    return new Promise((resolve) => {
      setUiDialog({ kind: 'confirm', title, message, danger, resolve })
    })
  }

  async function openMembersModal(domain) {
    setMembersModalDomain(domain)
    setMemberMsg('')
    setNewMemberUsername('')
    setWebsiteMembers([])
    if (user?.role === 'superadmin' && usersList.length === 0) loadUsers()
    try {
      const res = await apiFetch(`/api/v1/websites/members?domain=${encodeURIComponent(domain)}`)
      if (res.ok) {
        const d = await res.json()
        setWebsiteMembers(d.members || [])
      }
    } catch {}
  }

  async function handleAddWebsiteMember(e) {
    e.preventDefault()
    if (!membersModalDomain || !newMemberUsername.trim()) return
    await withBusy('member.add', async () => {
      setMemberMsg('')
      const res = await apiFetch('/api/v1/websites/members', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain: membersModalDomain, username: newMemberUsername.trim(), role: newMemberRole }),
      })
      const data = await res.json()
      if (!res.ok) return setMemberMsg('❌ ' + (data.error || 'Gagal menambah akses'))
      setNewMemberUsername('')
      setMemberMsg('✅ Akses user ditambahkan')
      pushToast('success', `Akses ${membersModalDomain} diberikan ke ${newMemberUsername.trim()}`)
      openMembersModal(membersModalDomain)
    })
  }

  async function handleRemoveWebsiteMember(domain, uid) {
    const ok = await askConfirm('Cabut Akses User', `Cabut hak akses user ini dari domain ${domain}?`, true)
    if (!ok) return
    await withBusy(`member.del.${uid}`, async () => {
      const res = await apiFetch('/api/v1/websites/members', {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain, user_id: uid }),
      })
      if (res.ok) {
        pushToast('success', `Akses user pada ${domain} dicabut`)
        openMembersModal(domain)
      }
    })
  }

  async function handleSelfChangePassword(e) {
    e.preventDefault()
    await withBusy('account.pass', async () => {
      setSelfPassMsg('')
      const res = await apiFetch('/api/v1/account/password', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ old_password: oldSelfPass, new_password: newSelfPass }),
      })
      const data = await res.json()
      if (!res.ok) return setSelfPassMsg('❌ ' + (data.error || 'Gagal mengubah password'))
      setOldSelfPass('')
      setNewSelfPass('')
      setShowPassModal(false)
      pushToast('success', 'Password berhasil diperbarui. Sesi lama telah diinvalidasi.')
    })
  }

  async function handleCreateWebsite(e) {
    e.preventDefault()
    await withBusy('website.create', async () => {
      setSiteMsg('')
      const res = await apiFetch('/api/v1/websites', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          domain: siteDomain,
          engine: siteEngine,
          runtime_type: siteRuntime,
          runtime_version: siteRuntimeVer,
          proxy_port: Number(siteProxyPort) || 0,
          owner_user_id: Number(siteOwnerId) || 0,
          quota_storage_mb: Number(siteQuotaStorageMB) || 0,
          quota_bw_gb: Number(siteQuotaBWGB) || 0,
          limit_ram_mb: Number(siteLimitRAMMB) || 0,
          limit_cpu_pct: Number(siteLimitCPUPct) || 0,
        }),
      })
      const data = await res.json()
      if (!res.ok) return setSiteMsg(data.error || 'Gagal membuat website')

      const createdSite = data.website
      const wantDB = siteAutoDB || siteAutoApp === 'wordpress'
      let dbInfo = null
      let appInfo = null

      if (wantDB) {
        const creds = generateSiteDbCreds(createdSite.domain)
        const dbRes = await apiFetch('/api/v1/databases', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            engine: 'mariadb',
            db_name: creds.dbName,
            db_user: creds.dbUser,
            db_pass: creds.dbPass,
          }),
        })
        const dbData = await dbRes.json()
        dbInfo = dbRes.ok
          ? { ok: true, ...creds }
          : { ok: false, error: dbData.error || 'Gagal membuat database MariaDB' }
        if (dbRes.ok) loadDatabases()
      }

      if (siteAutoApp === 'wordpress' && createdSite.doc_root) {
        const wpRes = await apiFetch('/api/v1/websites/install-app', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ app_id: 'wordpress', doc_root: createdSite.doc_root, git_url: '', version: '' }),
        })
        const wpData = await wpRes.json()
        appInfo = wpRes.ok
          ? { ok: true, message: wpData.message || 'WordPress berhasil dipasang' }
          : { ok: false, error: wpData.error || 'Gagal memasang WordPress' }
      }

      setSiteDomain('')
      setSiteAutoDB(false)
      setSiteAutoApp('')
      setShowCreateSite(false)
      setSiteMsg(`Website ${createdSite.domain} berhasil dibuat (${createdSite.web_engine})`)
      if (wantDB || siteAutoApp) {
        setSiteResultModal({ site: createdSite, db: dbInfo, app: appInfo })
      }
      loadWebsites()
      loadInsights()
    })
  }

  async function loadSiteUsage(domain) {
    if (!domain) return
    try {
      const res = await apiFetch(`/api/v1/websites/usage?domain=${encodeURIComponent(domain)}`)
      if (res.ok) setSiteUsage(await res.json())
    } catch {}
  }

  async function handleSaveSiteLimits(e) {
    e.preventDefault()
    if (!managedSite) return
    await withBusy('site.limits', async () => {
      const res = await apiFetch('/api/v1/websites/limits', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          domain: managedSite.domain,
          quota_storage_mb: Number(editLimits.quota_storage_mb) || 0,
          quota_bw_gb: Number(editLimits.quota_bw_gb) || 0,
          limit_ram_mb: Number(editLimits.limit_ram_mb) || 0,
          limit_cpu_pct: Number(editLimits.limit_cpu_pct) || 0,
        }),
      })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal menyimpan limit resource')
      pushToast('success', `Limit resource ${managedSite.domain} disimpan (0 = Unlimited)`)
      loadWebsites()
      loadSiteUsage(managedSite.domain)
    })
  }

  async function handleSetSiteDocRoot(mode) {
    if (!managedSite) return
    await withBusy(`site.docroot.${mode}`, async () => {
      const res = await apiFetch('/api/v1/websites/docroot', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain: managedSite.domain, mode }),
      })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal mengubah Document Root')
      setManagedSite((prev) => (prev ? { ...prev, doc_root: data.doc_root || prev.doc_root } : prev))
      setSiteMsg(`Document Root ${managedSite.domain} diubah ke mode ${mode === 'laravel' ? 'Laravel (public_html/public)' : 'Standard (public_html)'}`)
      pushToast('success', `Document Root diubah ke ${mode === 'laravel' ? 'Laravel (public/)' : 'Standard (public_html)'}!`)
      loadWebsites()
    })
  }

  async function handleDeleteWebsite(domain, engine) {
    const ok = await askConfirm('Hapus Website', `Hapus website ${domain} beserta konfigurasi virtual host-nya?`, true)
    if (!ok) return
    await withBusy(`site.del.${domain}`, async () => {
      const res = await apiFetch('/api/v1/websites', {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain, engine }),
      })
      if (res.ok) {
        if (managedSite?.domain === domain) setManagedSite(null)
        setSiteMsg(`Website ${domain} dihapus`)
        pushToast('success', `Website ${domain} berhasil dihapus`)
        loadWebsites()
        loadInsights()
      }
    })
  }

  async function handleToggleSiteStatus(w) {
    const next = w.status === 'active' ? 'suspended' : 'active'
    await withBusy(`site.st.${w.domain}`, async () => {
      const res = await apiFetch('/api/v1/websites/status', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain: w.domain, status: next }),
      })
      if (res.ok) loadWebsites()
    })
  }

  async function handleChangeSitePHP(domain, engine, version) {
    await withBusy('site.php', async () => {
      const res = await apiFetch('/api/v1/websites/php', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain, engine, version }),
      })
      const d = await res.json()
      setSiteMsg(res.ok ? `PHP untuk ${domain} diubah ke ${version}` : d.error || 'Gagal ubah PHP')
      loadWebsites()
    })
  }

  async function handleIssueLetsEncrypt(e, domain, webroot) {
    e.preventDefault()
    await withBusy('ssl.le', async () => {
      setSslMsg('')
      const res = await apiFetch('/api/v1/ssl/letsencrypt', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain, webroot, email: sslEmail || user.email, auto_renew: sslAutoRenew }),
      })
      const d = await res.json()
      setSslMsg(res.ok ? `Let's Encrypt SSL aktif untuk ${domain}${sslAutoRenew ? ' (Auto-Renew ON)' : ''}` : d.error || 'Gagal issue SSL')
      loadWebsites()
    })
  }

  async function handleUploadCustomSSL(e, domain) {
    e.preventDefault()
    await withBusy('ssl.custom', async () => {
      setSslMsg('')
      const res = await apiFetch('/api/v1/ssl/custom', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain, cert_pem: sslCertPEM, key_pem: sslKeyPEM, ca_bundle: sslCABundle }),
      })
      const d = await res.json()
      setSslMsg(res.ok ? `Custom/Paid SSL terpasang untuk ${domain}` : d.error || 'Gagal pasang Custom SSL')
      loadWebsites()
    })
  }

  async function handleEnablePanelSSL(e) {
    e.preventDefault()
    if (!panelSslDomain) return
    await withBusy('panel.ssl.enable', async () => {
      setPanelSslMsg('Memproses sertifikat Free SSL untuk NusaPanel (:8443)...')
      const res = await apiFetch('/api/v1/panel/ssl/enable', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          domain: panelSslDomain,
          email: panelSslEmail || user.email,
          auto_renew: true,
        }),
      })
      const data = await res.json()
      if (!res.ok) {
        setPanelSslMsg(data.error || 'Gagal mengaktifkan SSL untuk NusaPanel')
        return
      }
      setPanelSslMsg(`Free SSL NusaPanel aktif! Panel sedang restart ke HTTPS — buka ${data.url}`)
      setTimeout(() => { window.location.href = data.url }, 3500)
    })
  }

  async function handleDisablePanelSSL() {
    if (!confirm('Nonaktifkan HTTPS pada NusaPanel (:8443) dan kembali ke HTTP?')) return
    await withBusy('panel.ssl.disable', async () => {
      const res = await apiFetch('/api/v1/panel/ssl/disable', { method: 'POST' })
      const data = await res.json()
      if (!res.ok) return setPanelSslMsg(data.error || 'Gagal menonaktifkan SSL panel')
      setPanelSslMsg('SSL NusaPanel dinonaktifkan. Panel restart ke HTTP (:8443)...')
      setTimeout(() => { window.location.href = `http://${window.location.hostname}:8443` }, 3500)
    })
  }

  async function handleInstallSiteApp(appID, docRoot) {
    await withBusy(`site.app.${appID}`, async () => {
      setSiteAppMsg(`Mengunduh & memasang ${appID} dari repo resmi...`)
      const res = await apiFetch('/api/v1/websites/install-app', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ app_id: appID, doc_root: docRoot, git_url: siteGitURL, version: appID === 'laravel' ? laravelVer : '' }),
      })
      const d = await res.json()
      setSiteAppMsg(res.ok ? d.message || `${appID} berhasil dipasang` : d.error || `Gagal pasang ${appID}`)
    })
  }

  // Services & PHP
  async function handleServiceControl(service, action, skipSwitchCheck = false) {
    if (!skipSwitchCheck && (action === 'start' || action === 'restart')) {
      const apacheSvc = servicesList.find((s) => s.id === 'apache2' || s.id === 'httpd')
      const nginxSvc = servicesList.find((s) => s.id === 'nginx')
      if (service === 'nginx' && apacheSvc?.active) {
        setSwitchConfirm({ from: apacheSvc.id, fromLabel: apacheSvc.label, to: 'nginx', toLabel: 'Nginx Web Server' })
        return
      }
      if ((service === 'apache2' || service === 'httpd') && nginxSvc?.active) {
        setSwitchConfirm({ from: 'nginx', fromLabel: 'Nginx Web Server', to: service, toLabel: apacheSvc?.label || 'Apache Web Server' })
        return
      }
    }
    await withBusy(`svc.${service}`, async () => {
      setSvcMsg('')
      const res = await apiFetch('/api/v1/services/control', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ service, action }),
      })
      const data = await res.json()
      setSvcMsg(res.ok ? `Service ${service}: ${action} berhasil` : data.error || 'Gagal kontrol service')
      loadServices()
    })
  }

  async function handleConfirmSwitchEngine() {
    if (!switchConfirm) return
    const { from, to, toLabel } = switchConfirm
    setSwitchConfirm(null)
    await withBusy(`switch.${to}`, async () => {
      setSvcMsg(`Menghentikan ${from} dan menyalakan ${toLabel}...`)
      await apiFetch('/api/v1/services/control', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ service: from, action: 'stop' }),
      })
      const res = await apiFetch('/api/v1/services/control', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ service: to, action: 'start' }),
      })
      const data = await res.json()
      setSvcMsg(res.ok ? `Berhasil switch ke ${toLabel}` : data.error || `Gagal start ${toLabel}`)
      loadServices()
    })
  }

  async function handleInstallModule(mod) {
    await withBusy(`mod.${mod}`, async () => {
      setSvcMsg(`Menginstall ${mod}...`)
      const res = await apiFetch('/api/v1/modules/install', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ module: mod }),
      })
      const data = await res.json()
      setSvcMsg(res.ok ? data.message || `Modul ${mod} terpasang` : data.error || `Gagal install ${mod}`)
      loadServices()
      loadPhpVersions()
    })
  }

  async function handleUpgradeSystem() {
    await withBusy('sys.upgrade', async () => {
      setSvcMsg('Memperbarui paket Linux...')
      const res = await apiFetch('/api/v1/system/upgrade', { method: 'POST' })
      const data = await res.json()
      setSvcMsg(res.ok ? data.message || 'Sistem diperbarui' : data.error || 'Gagal update sistem')
    })
  }

  async function handleCheckPanelUpdate() {
    await withBusy('sys.checkUpdate', async () => {
      setPanelUpdateInfo(null)
      setSvcMsg('Mengecek rilis terbaru NusaPanel di GitHub...')
      const res = await apiFetch('/api/v1/system/update-check')
      const data = await res.json()
      if (!res.ok) {
        setSvcMsg(data.error || 'Gagal mengecek update NusaPanel')
        return
      }
      if (data.has_update) {
        setPanelUpdateInfo(data)
        setSvcMsg(`Update tersedia: ${data.latest_version} (saat ini v${data.current_version})`)
      } else {
        setSvcMsg(`NusaPanel v${data.current_version} (${data.repo}): ${data.message}`)
      }
    })
  }

  async function handleApplyPanelUpdate() {
    if (!panelUpdateInfo?.latest_version) return
    await withBusy('sys.applyUpdate', async () => {
      setSvcMsg(`Mengunduh & memverifikasi SHA-256 NusaPanel ${panelUpdateInfo.latest_version}...`)
      const res = await apiFetch('/api/v1/system/update-apply', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          repo: panelUpdateInfo.repo,
          tag: panelUpdateInfo.latest_version,
        }),
      })
      const data = await res.json()
      if (!res.ok) {
        setSvcMsg(data.error || 'Gagal memasang update NusaPanel')
        return
      }
      setPanelUpdateInfo(null)
      setSvcMsg(data.message || 'Update berhasil dipasang! Memuat ulang panel...')
      setTimeout(() => window.location.reload(), 3500)
    })
  }

  async function handleSavePhpConfig(e) {
    e.preventDefault()
    await withBusy('php.save', async () => {
      setPhpMsg('')
      const res = await apiFetch('/api/v1/php/config', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          version: phpCfgVer,
          memory_limit: phpMem,
          upload_max_filesize: phpUpload,
          post_max_size: phpPost,
          max_execution_time: Number(phpExec) || 60,
          max_input_vars: Number(phpVars) || 3000,
        }),
      })
      const data = await res.json()
      setPhpMsg(res.ok ? `Konfigurasi PHP ${phpCfgVer} tersimpan & PHP-FPM di-reload` : data.error || 'Gagal simpan config PHP')
    })
  }

  async function handleTogglePhpExt(ext, installed) {
    await withBusy(`php.ext.${ext}`, async () => {
      setPhpExtMsg('')
      const endpoint = installed ? '/api/v1/php/extensions/remove' : '/api/v1/php/extensions/install'
      const res = await apiFetch(endpoint, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ version: phpCfgVer, ext }),
      })
      const data = await res.json()
      setPhpExtMsg(res.ok ? (data.message || `Ekstensi ${ext} diperbarui`) : (data.error || `Gagal ubah ekstensi ${ext}`))
      await loadPhpExtensions(phpCfgVer)
    })
  }

  // Apps
  async function handleCreateApp(e) {
    e.preventDefault()
    const targetSiteId = Number(appWebsiteId || websites[0]?.id || 0)
    if (!targetSiteId) {
      setAppErr(true)
      return setAppMsg('Pilih website/domain terlebih dahulu.')
    }
    await withBusy('app.create', async () => {
      setAppMsg('')
      setAppErr(false)
      const res = await apiFetch('/api/v1/apps', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          website_id: targetSiteId,
          name: appName,
          runtime: appRuntime,
          work_dir: appWorkDir,
          start_cmd: appStartCmd,
          port: Number(appPort) || 3000,
        }),
      })
      const data = await res.json()
      if (!res.ok) {
        setAppErr(true)
        return setAppMsg(data.error || 'Gagal membuat app')
      }
      setAppName('')
      setAppErr(false)
      setAppMsg(`App ${data.app.name} (${data.app.systemd_unit}) berhasil dibuat`)
      loadApps()
      loadInsights()
    })
  }

  async function handleAppControl(name, action) {
    await withBusy(`app.${name}`, async () => {
      const res = await apiFetch('/api/v1/apps/control', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, action }),
      })
      const data = await res.json()
      setAppErr(!res.ok)
      setAppMsg(res.ok ? `App ${name}: ${action} berhasil` : data.error || 'Gagal kontrol app')
    })
  }

  function genStrongDbPass() {
    const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%^&*'
    const arr = new Uint32Array(16)
    window.crypto.getRandomValues(arr)
    return Array.from(arr, (n) => chars[n % chars.length]).join('')
  }

  function handleDbNameChange(val) {
    setDbName(val)
    if (!dbUserTouched) {
      const clean = val.replace(/[^a-zA-Z0-9_]/g, '_').slice(0, 28)
      setDbUser(clean)
    }
    if (!dbPass) {
      setDbPass(genStrongDbPass())
    }
  }

  // DB
  async function handleCreateDB(e) {
    e.preventDefault()
    await withBusy('db.create', async () => {
      setDbMsg('')
      const res = await apiFetch('/api/v1/databases', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ engine: dbEngine, db_name: dbName, db_user: dbUser, db_pass: dbPass }),
      })
      const data = await res.json()
      if (!res.ok) return setDbMsg(data.error || 'Gagal membuat database')
      setDbName('')
      setDbUser('')
      setDbUserTouched(false)
      setDbPass(genStrongDbPass())
      setDbMsg(`Database ${data.database.db_name} (${data.database.engine}) dibuat`)
      loadDatabases()
      loadInsights()
    })
  }

  async function handleDeleteDB(db) {
    if (!confirm(`Hapus permanen database ${db.db_name} (${db.engine}) beserta user ${db.db_user}?`)) return
    await withBusy(`db.del.${db.db_name}`, async () => {
      const res = await apiFetch('/api/v1/databases', {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ db_name: db.db_name }),
      })
      const data = await res.json()
      setDbMsg(res.ok ? `Database ${db.db_name} berhasil dihapus` : (data.error || 'Gagal menghapus database'))
      loadDatabases()
      loadInsights()
    })
  }

  async function handleToggleDbRemote(db, enable) {
    await withBusy(`db.remote.${db.db_name}`, async () => {
      const res = await apiFetch('/api/v1/databases/remote', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          engine: db.engine,
          db_name: db.db_name,
          db_user: db.db_user,
          db_pass: dbPass,
          allowed_host: dbRemoteHost || '%',
          enable,
        }),
      })
      const data = await res.json()
      if (!res.ok) return setDbMsg(data.error || 'Gagal ubah remote access')
      setDbMsg(enable ? `Remote dibuka (${dbRemoteHost || '%'}) untuk ${db.db_name}` : `Remote ditutup untuk ${db.db_name}`)
      loadDatabases()
    })
  }

  // File Manager
  function joinRel(name) {
    return filePath ? `${filePath}/${name}` : name
  }

  function handleOpenEntry(entry) {
    const nextPath = joinRel(entry.name)
    if (entry.is_dir) {
      loadFiles(nextPath)
      return
    }
    apiFetch(`/api/v1/files/read?path=${encodeURIComponent(nextPath)}`)
      .then((r) => r.json())
      .then((d) => {
        if (d.error) return setFileMsg(d.error)
        setEditingFile({ path: nextPath, content: d.content || '' })
      })
  }

  function handleUpDir() {
    if (!filePath) return
    const parts = filePath.split('/').filter(Boolean)
    parts.pop()
    loadFiles(parts.join('/'))
  }

  function toggleSelectFile(name) {
    setSelectedFiles((prev) => (prev.includes(name) ? prev.filter((x) => x !== name) : [...prev, name]))
  }

  async function handleNewFilePrompt() {
    const name = window.prompt('Nama file baru (mis. index.php):')
    if (!name) return
    await withBusy('file.new', async () => {
      const res = await apiFetch('/api/v1/files/write', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ rel_path: joinRel(name), content: '' }),
      })
      if (res.ok) {
        setFileMsg(`File ${name} dibuat`)
        loadFiles(filePath)
      }
    })
  }

  async function handleNewFolderPrompt() {
    const name = window.prompt('Nama folder baru:')
    if (!name) return
    await withBusy('file.mkdir', async () => {
      const res = await apiFetch('/api/v1/files/mkdir', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ rel_path: joinRel(name) }),
      })
      if (res.ok) {
        setFileMsg(`Folder ${name} dibuat`)
        loadFiles(filePath)
      }
    })
  }

  async function handleFileOp(op) {
    if (selectedFiles.length === 0) return setFileMsg('Pilih minimal 1 file/folder terlebih dahulu.')
    const targetName = selectedFiles[0]
    const srcRel = joinRel(targetName)

    if (op === 'delete') {
      if (!window.confirm(`Hapus ${selectedFiles.length} item terpilih?`)) return
      await withBusy('file.delete', async () => {
        for (const name of selectedFiles) {
          await apiFetch('/api/v1/files/delete', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ rel_path: joinRel(name) }),
          })
        }
        setFileMsg('Item terpilih dihapus')
        loadFiles(filePath)
      })
    } else if (op === 'rename') {
      const dst = window.prompt('Nama baru:', targetName)
      if (!dst || dst === targetName) return
      await withBusy('file.rename', async () => {
        const res = await apiFetch('/api/v1/files/rename', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ src_rel: srcRel, dst_rel: !dst.includes('/') ? joinRel(dst) : dst }),
        })
        const d = await res.json()
        setFileMsg(res.ok ? 'Berhasil ganti nama' : d.error)
        loadFiles(filePath)
      })
    } else if (op === 'move' || op === 'copy') {
      setMoveCopyModal({
        mode: op,
        items: [...selectedFiles],
        dest: filePath || '',
      })
    } else if (op === 'chmod') {
      const mode = window.prompt('Permission oktal (mis. 0755 atau 0644):', '0755')
      if (!mode) return
      await withBusy('file.chmod', async () => {
        const res = await apiFetch('/api/v1/files/chmod', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ rel_path: srcRel, mode }),
        })
        const d = await res.json()
        setFileMsg(res.ok ? `Permission ${targetName} diubah ke ${mode}` : d.error)
        loadFiles(filePath)
      })
    } else if (op === 'compress') {
      await withBusy('file.zip', async () => {
        const res = await apiFetch('/api/v1/files/compress', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ rel_path: srcRel, zip_rel: `${srcRel}.zip` }),
        })
        const d = await res.json()
        setFileMsg(res.ok ? `Dikompres ke ${targetName}.zip` : d.error)
        loadFiles(filePath)
      })
    } else if (op === 'extract') {
      setExtractModal({ name: targetName, status: 'extracting', message: `Sedang mengekstrak ${targetName}...` })
      await withBusy('file.unzip', async () => {
        try {
          const res = await apiFetch('/api/v1/files/extract', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ zip_rel: srcRel, dest_rel: filePath }),
          })
          let d = {}
          try { d = await res.json() } catch {}
          if (!res.ok) {
            const msg = d.error || `Extract gagal (HTTP ${res.status})`
            setExtractModal({ name: targetName, status: 'error', message: msg })
            setFileMsg(msg)
            pushToast('error', msg)
            return
          }
          let finalData = d
          if (d.job_id && d.status === 'running') {
            while (true) {
              await new Promise((r) => setTimeout(r, 1500))
              const stRes = await apiFetch(`/api/v1/files/extract/status?id=${encodeURIComponent(d.job_id)}`)
              let stData = {}
              try { stData = await stRes.json() } catch {}
              if (!stRes.ok) {
                const msg = stData.error || `Gagal cek status extract (HTTP ${stRes.status})`
                setExtractModal({ name: targetName, status: 'error', message: msg })
                setFileMsg(msg)
                pushToast('error', msg)
                return
              }
              if (stData.status === 'done') {
                finalData = stData
                break
              }
              if (stData.status === 'error') {
                const msg = stData.error || 'Extract gagal'
                setExtractModal({ name: targetName, status: 'error', message: msg })
                setFileMsg(msg)
                pushToast('error', msg)
                return
              }
            }
          }
          const cnt = finalData.files_extracted ?? 0
          const mb = ((finalData.bytes_extracted || 0) / 1024 / 1024).toFixed(2)
          const okMsg = cnt > 0
            ? `Berhasil mengekstrak ${cnt} file (${mb} MB) ke folder ini!`
            : 'Arsip berhasil diekstrak ke folder ini!'
          setExtractModal({ name: targetName, status: 'done', message: okMsg })
          setFileMsg(okMsg)
          pushToast('success', okMsg)
          loadFiles(filePath)
          setTimeout(() => {
            setExtractModal((cur) => (cur?.status === 'done' ? null : cur))
          }, 1800)
        } catch (err) {
          const msg = 'Koneksi terputus saat extract: ' + (err?.message || 'timeout')
          setExtractModal({ name: targetName, status: 'error', message: msg })
          setFileMsg(msg)
        }
      })
    } else if (op === 'edit') {
      const entry = filesList.find((x) => x.name === targetName)
      if (entry && !entry.is_dir) handleOpenEntry(entry)
    }
  }

  async function handleConfirmMoveCopy(e) {
    e.preventDefault()
    if (!moveCopyModal || moveCopyModal.items.length === 0) return
    const mode = moveCopyModal.mode
    let rawDest = (moveCopyModal.dest || '').trim()
    const homePrefix = `/home/${user?.username}/web/`
    if (rawDest.startsWith(homePrefix)) {
      rawDest = rawDest.slice(homePrefix.length)
    } else if (rawDest === `/home/${user?.username}/web`) {
      rawDest = ''
    }
    rawDest = rawDest.replace(/^\/+|\/+$/g, '')
    await withBusy(`file.${mode}`, async () => {
      let okCount = 0
      let lastErr = ''
      for (const itemName of moveCopyModal.items) {
        const srcRel = joinRel(itemName)
        const dstRel = rawDest ? `${rawDest}/${itemName}` : itemName
        if (srcRel === dstRel) {
          lastErr = 'Path tujuan sama dengan sumber'
          continue
        }
        const endpoint = mode === 'move' ? '/api/v1/files/rename' : '/api/v1/files/copy'
        const res = await apiFetch(endpoint, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ src_rel: srcRel, dst_rel: dstRel }),
        })
        let d = {}
        try { d = await res.json() } catch {}
        if (res.ok) okCount++
        else lastErr = d.error || `Gagal ${mode} ${itemName}`
      }
      if (okCount > 0 && !lastErr) {
        const msg = `${okCount} item berhasil ${mode === 'move' ? 'dipindahkan' : 'disalin'}!`
        setFileMsg(msg)
        pushToast('success', msg)
        setMoveCopyModal(null)
      } else {
        const msg = lastErr || 'Operasi gagal'
        setFileMsg(msg)
        pushToast('error', msg)
      }
      loadFiles(filePath)
    })
  }

  async function handleResetDbPassword(e) {
    e.preventDefault()
    if (!dbPassModal || !dbNewPassInput) return
    await withBusy('db.pass', async () => {
      const res = await apiFetch('/api/v1/databases/password', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ db_name: dbPassModal.db_name, new_pass: dbNewPassInput }),
      })
      const data = await res.json()
      if (!res.ok) return pushToast('error', data.error || 'Gagal mengganti password DB')
      pushToast('success', `Password DB user ${dbPassModal.db_user} berhasil diperbarui!`)
      setDbPassModal(null)
      setDbNewPassInput('')
    })
  }

  function handleQueueFiles(fileListObj) {
    setUploadNotice('')
    const arr = Array.from(fileListObj || []).map((f) => ({ file: f, status: 'pending', progress: 0, error: '' }))
    setUploadQueue((prev) => [...prev, ...arr])
  }

  function uploadWithProgress(url, formData, onProgress) {
    return new Promise((resolve) => {
      const xhr = new XMLHttpRequest()
      xhr.open('POST', url, true)
      xhr.withCredentials = true
      xhr.upload.onprogress = (ev) => {
        if (ev.lengthComputable && ev.total > 0) {
          const pct = Math.min(99, Math.round((ev.loaded / ev.total) * 100))
          onProgress(pct)
        }
      }
      xhr.onload = () => {
        let data = {}
        try { data = JSON.parse(xhr.responseText || '{}') } catch {}
        if (xhr.status === 401) setUser(null)
        resolve({ ok: xhr.status >= 200 && xhr.status < 300, status: xhr.status, error: data.error || '' })
      }
      xhr.onerror = () => resolve({ ok: false, status: 0, error: 'Koneksi terputus saat upload' })
      xhr.onabort = () => resolve({ ok: false, status: 0, error: 'Upload dibatalkan' })
      xhr.ontimeout = () => resolve({ ok: false, status: 408, error: 'Upload timeout (koneksi terlalu lambat)' })
      xhr.send(formData)
    })
  }

  async function uploadFileChunked(fileObj, onProgress) {
    const CHUNK_SIZE = 4 * 1024 * 1024 // 4 MB per chunk (lolos batas 100MB Cloudflare)
    if (fileObj.size <= CHUNK_SIZE) {
      const fd = new FormData()
      fd.append('file', fileObj)
      fd.append('dir', filePath)
      return uploadWithProgress('/api/v1/files/upload', fd, onProgress)
    }
    const totalChunks = Math.ceil(fileObj.size / CHUNK_SIZE)
    for (let idx = 0; idx < totalChunks; idx++) {
      const start = idx * CHUNK_SIZE
      const end = Math.min(fileObj.size, start + CHUNK_SIZE)
      const blob = fileObj.slice(start, end)
      const fd = new FormData()
      fd.append('file', blob, fileObj.name)
      fd.append('dir', filePath)
      fd.append('filename', fileObj.name)
      fd.append('chunk_index', String(idx))
      fd.append('total_chunks', String(totalChunks))
      fd.append('total_size', String(fileObj.size))
      const res = await uploadWithProgress('/api/v1/files/upload-chunk', fd, (chunkPct) => {
        const overall = Math.min(99, Math.round(((idx + chunkPct / 100) / totalChunks) * 100))
        onProgress(overall)
      })
      if (!res.ok) return res
    }
    return { ok: true, status: 200, error: '' }
  }

  async function handleUploadAllQueue() {
    if (isUploading || uploadQueue.length === 0) return
    setIsUploading(true)
    setUploadNotice('')
    try {
      let allOk = true
      for (let i = 0; i < uploadQueue.length; i++) {
        if (uploadQueue[i].status === 'done') continue
        setUploadQueue((prev) => prev.map((it, idx) => (idx === i ? { ...it, status: 'uploading', progress: 0, error: '' } : it)))
        const res = await uploadFileChunked(uploadQueue[i].file, (pct) => {
          setUploadQueue((prev) => prev.map((it, idx) => (idx === i ? { ...it, progress: pct } : it)))
        })
        if (!res.ok) allOk = false
        setUploadQueue((prev) => prev.map((it, idx) => (
          idx === i
            ? {
                ...it,
                status: res.ok ? 'done' : 'error',
                progress: res.ok ? 100 : it.progress,
                error: res.ok ? '' : (res.error || `Gagal (HTTP ${res.status})`),
              }
            : it
        )))
      }
      loadFiles(filePath)
      if (allOk) {
        setUploadNotice('✅ Upload selesai 100%! Menutup jendela secara otomatis...')
        pushToast('success', 'Semua file berhasil diupload (100%)!')
        setTimeout(() => {
          setShowUploadModal(false)
          setUploadQueue([])
          setUploadNotice('')
        }, 1600)
      } else {
        setUploadNotice('❌ Sebagian upload gagal. Periksa pesan error pada daftar file di atas.')
        pushToast('error', 'Ada file yang gagal diupload')
      }
    } catch (err) {
      const msg = err?.message || 'Terjadi kesalahan saat memulai upload'
      setUploadNotice(`❌ ${msg}`)
      pushToast('error', msg)
    } finally {
      setIsUploading(false)
    }
  }

  async function handleSaveEditingFile() {
    if (!editingFile) return
    await withBusy('file.save', async () => {
      const res = await apiFetch('/api/v1/files/write', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ rel_path: editingFile.path, content: editingFile.content }),
      })
      const data = await res.json()
      if (!res.ok) return setFileMsg(data.error || 'Gagal simpan file')
      setFileMsg(`File ${editingFile.path} tersimpan`)
      setEditingFile(null)
      loadFiles(filePath)
    })
  }

  async function handleCreateFTP(e) {
    e.preventDefault()
    await withBusy('ftp.create', async () => {
      setFtpMsg('')
      const res = await apiFetch('/api/v1/ftp/users', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ftp_user: ftpUser, sub_dir: ftpSubDir, password: ftpPass }),
      })
      const data = await res.json()
      if (!res.ok) return setFtpMsg(data.error || 'Gagal membuat akun FTP')
      setFtpUser('')
      setFtpPass('')
      setFtpMsg(`Akun FTP dibuat (chroot: ${data.home_dir})`)
    })
  }

  // Backup & Restore handlers
  async function handleCreateBackup(e) {
    e.preventDefault()
    const targetDomain = backupDomain || (websites[0]?.domain || '')
    if (!targetDomain) return setBackupMsg('❌ Pilih domain terlebih dahulu')
    await withBusy('backup.create', async () => {
      setBackupMsg('')
      try {
        const res = await apiFetch('/api/v1/backups', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            domain: targetDomain,
            scope: backupScope,
            destination: backupDest,
            db_name: backupDBName,
          }),
        })
        let data = {}
        try { data = await res.json() } catch {}
        if (!res.ok) {
          setBackupMsg('❌ ' + (data.error || `Gagal membuat backup (HTTP ${res.status})`))
          loadBackups(backupFilterDomain)
          return
        }
        setBackupMsg(`✅ Backup ${targetDomain} (${backupScope} → ${backupDest}) berhasil dibuat!`)
        loadBackups(backupFilterDomain)
      } catch (err) {
        setBackupMsg('❌ Gagal menghubungi server saat backup: ' + (err?.message || 'timeout/network error'))
      }
    })
  }

  async function handleRestoreBackup(b) {
    const label = b.file_path ? b.file_path.split('/').pop() : `backup-${b.domain}.tar.gz`
    const ok = await askConfirm(
      'Restore Backup Domain',
      `Pulihkan backup ${label} ke domain ${b.domain}? File public_html & database akan dipulihkan dan website + database otomatis diaktifkan.`,
      false
    )
    if (!ok) return
    await withBusy(`backup.restore.${b.id}`, async () => {
      setBackupMsg('')
      const res = await apiFetch('/api/v1/backups/restore', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: b.id }),
      })
      const data = await res.json()
      if (!res.ok) {
        pushToast('error', data.error || 'Restore gagal')
        return setBackupMsg('❌ ' + (data.error || 'Restore gagal'))
      }
      setBackupMsg(`✅ Restore ${b.domain} berhasil! Website & database telah aktif kembali.`)
      pushToast('success', `Restore ${b.domain} berhasil!`)
      loadWebsites()
    })
  }

  async function handleDeleteBackup(b) {
    const label = b.file_path ? b.file_path.split('/').pop() : `backup-${b.domain}.tar.gz`
    const ok = await askConfirm('Hapus Backup', `Hapus arsip backup ${label} (${b.domain})?`, true)
    if (!ok) return
    await withBusy(`backup.del.${b.id}`, async () => {
      setBackupMsg('')
      const res = await apiFetch('/api/v1/backups', {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: b.id }),
      })
      const data = await res.json()
      if (!res.ok) {
        pushToast('error', data.error || 'Gagal menghapus backup')
        return setBackupMsg('❌ ' + (data.error || 'Gagal menghapus backup'))
      }
      setBackupMsg(`Backup #${b.id} (${b.domain}) dihapus.`)
      pushToast('success', `Backup ${b.domain} dihapus`)
      loadBackups(backupFilterDomain)
    })
  }

  async function handleSaveSchedule(e) {
    e.preventDefault()
    const targetDomain = schedDomain || (websites[0]?.domain || '')
    if (!targetDomain) return setBackupMsg('Pilih domain terlebih dahulu')
    await withBusy('backup.schedule', async () => {
      setBackupMsg('')
      const res = await apiFetch('/api/v1/backups/schedules', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          domain: targetDomain,
          enabled: schedEnabled,
          frequency: schedFreq,
          scope: schedScope,
          destination: schedDest,
          keep_local: Number(schedKeepLocal) || 0,
          keep_cloud: Number(schedKeepCloud) || 0,
        }),
      })
      const data = await res.json()
      if (!res.ok) return setBackupMsg(data.error || 'Gagal menyimpan jadwal')
      setBackupMsg(`✅ Jadwal backup otomatis untuk ${targetDomain} (${schedFreq}) tersimpan!`)
      loadBackupSchedules()
    })
  }

  async function handleConnectGDrive(e) {
    e.preventDefault()
    await withBusy('backup.gdrive', async () => {
      setBackupMsg('')
      const res = await apiFetch('/api/v1/backups/gdrive/connect', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ client_id: gdriveClientId, client_secret: gdriveClientSecret }),
      })
      const data = await res.json()
      if (!res.ok) return setBackupMsg(data.error || 'Gagal menyambungkan Google Drive')
      window.open(data.auth_url, 'nusapanel_gdrive', 'width=560,height=680')
      setBackupMsg('Silakan selesaikan login Google Drive di jendela popup yang terbuka.')
    })
  }

  async function handleDisconnectGDrive() {
    await withBusy('backup.gdrive_off', async () => {
      const res = await apiFetch('/api/v1/backups/gdrive/disconnect', { method: 'POST' })
      if (res.ok) {
        setBackupMsg('Google Drive diputus.')
        loadGDriveStatus()
      }
    })
  }

  // Firewall
  async function handleAllowPort(e) {
    e.preventDefault()
    await withBusy('fw.allow', async () => {
      setFwMsg('')
      const res = await apiFetch('/api/v1/firewall/port', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ backend: fwBackend, port_range: fwPort, proto: fwProto }),
      })
      const data = await res.json()
      setFwMsg(res.ok ? `Port/Range ${fwPort}/${fwProto} dibuka (${fwBackend})` : data.error || 'Gagal buka port')
      loadFirewallRules()
    })
  }

  async function handleDenyPort() {
    await withBusy('fw.deny', async () => {
      const res = await apiFetch('/api/v1/firewall/deny-port', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ backend: fwBackend, port_range: fwPort, proto: fwProto }),
      })
      const data = await res.json()
      setFwMsg(res.ok ? `Port/Range ${fwPort}/${fwProto} ditutup (${fwBackend})` : data.error || 'Gagal tutup port')
      loadFirewallRules()
    })
  }

  async function handleUnblockFwIP() {
    if (!fwIP.trim()) return
    await withBusy('fw.unblock', async () => {
      setFwMsg('')
      const res = await apiFetch('/api/v1/firewall/unblock-ip', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ backend: fwBackend, ip: fwIP.trim() }),
      })
      const data = await res.json()
      setFwMsg(res.ok ? `Blokir IP ${fwIP} dilepas dari ${fwBackend}` : data.error || 'Gagal unblock IP')
      loadFirewallRules()
    })
  }

  async function handleWhitelistIP() {
    await withBusy('fw.wl', async () => {
      const res = await apiFetch('/api/v1/firewall/whitelist', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ backend: fwBackend, ip: fwIP }),
      })
      const data = await res.json()
      setFwMsg(res.ok ? `IP/Range ${fwIP} di-whitelist` : data.error || 'Gagal whitelist IP')
      loadFirewallRules()
    })
  }

  async function handleBlockIP(e) {
    e.preventDefault()
    await withBusy('fw.block', async () => {
      const res = await apiFetch('/api/v1/firewall/block', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ backend: fwBackend, ip: fwIP }),
      })
      const data = await res.json()
      setFwMsg(res.ok ? `IP/Range ${fwIP} diblokir` : data.error || 'Gagal blokir IP')
      loadFirewallRules()
    })
  }

  async function handleApplyFirewallDefaults(profile = 'standard') {
    setShowFwProfileModal(false)
    await withBusy('fw.defaults', async () => {
      const res = await apiFetch('/api/v1/firewall/defaults', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ backend: fwBackend, profile, admin_ip: fwAdminIP }),
      })
      const data = await res.json()
      setFwMsg(res.ok ? `Profil Firewall "${profile.toUpperCase()}" berhasil diterapkan!` : data.error || 'Gagal')
      loadFirewallRules()
    })
  }

  async function handleDeleteFwRule(id) {
    await withBusy(`fw.del.${id}`, async () => {
      await apiFetch('/api/v1/firewall/rules', {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id }),
      })
      loadFirewallRules()
    })
  }

  // DNS & SMTP
  async function handleCreateZone(e) {
    e.preventDefault()
    await withBusy('dns.zone', async () => {
      const res = await apiFetch('/api/v1/dns/zones', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain: dnsDomain, nameserver: dnsNs }),
      })
      const data = await res.json()
      setDnsMsg(res.ok ? `Zone ${dnsDomain} dibuat` : data.error || 'Gagal buat zone')
    })
  }

  async function handleAddRecord(e) {
    e.preventDefault()
    await withBusy('dns.rec', async () => {
      const res = await apiFetch('/api/v1/dns/records', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ domain: dnsDomain, name: recName, type: recType, ttl: 3600, content: recContent }),
      })
      const data = await res.json()
      setDnsMsg(res.ok ? `Record ${recType} ditambahkan ke ${dnsDomain}` : data.error || 'Gagal tambah record')
    })
  }

  async function handleSaveSmtp(e) {
    e.preventDefault()
    await withBusy('smtp.save', async () => {
      const res = await apiFetch('/api/v1/notify/smtp', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ host: smtpHost, port: Number(smtpPort) || 587, username: smtpUser, password: smtpPass, from: smtpFrom }),
      })
      const data = await res.json()
      setSmtpMsg(res.ok ? 'Konfigurasi SMTP tersimpan' : data.error || 'Gagal simpan SMTP')
    })
  }

  async function handleTestSmtp(e) {
    e.preventDefault()
    await withBusy('smtp.test', async () => {
      const res = await apiFetch('/api/v1/notify/test', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ to: smtpTestTo }),
      })
      const data = await res.json()
      setSmtpMsg(res.ok ? `Email test terkirim ke ${smtpTestTo}` : data.error || 'Gagal kirim test')
    })
  }

  function toggleWizardPkg(id) {
    setWizardSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]))
  }

  function isWizardPkgInstalled(id) {
    if (id === 'php8.2' || id === 'php8.3' || id === 'php8.4') {
      const ver = id.replace('php', '')
      return Array.isArray(phpVersions) && phpVersions.some((p) => String(p.version || p).includes(ver))
    }
    return Array.isArray(servicesList) && servicesList.some((s) => s.id === id && (s.installed || s.active))
  }

  useEffect(() => {
    if (showWizard && !wizardRunning) {
      setWizardSelected((prev) => prev.filter((id) => !isWizardPkgInstalled(id)))
    }
  }, [showWizard, servicesList, phpVersions])

  async function runWizardInstall() {
    if (wizardSelected.length === 0 || wizardRunning) return
    setWizardRunning(true)
    const updateLogs = (updater) => {
      setWizardLogs((prev) => {
        const next = typeof updater === 'function' ? updater(prev) : updater
        try { localStorage.setItem('nusapanel_wizard_logs', JSON.stringify(next.slice(-80))) } catch {}
        return next
      })
    }
    updateLogs([])
    for (const mod of wizardSelected) {
      updateLogs((prev) => [...prev, `⏳ Menginstall ${mod}...`])
      const res = await apiFetch('/api/v1/modules/install', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ module: mod }),
      })
      const data = await res.json()
      updateLogs((prev) => [...prev, res.ok ? `✅ ${mod}: ${data.message || 'berhasil'}` : `❌ ${mod}: ${data.error || 'gagal'}`])
    }
    setWizardRunning(false)
    loadServices()
    loadPhpVersions()
  }

  function formatUptime(sec) {
    if (!sec) return '0m'
    const d = Math.floor(sec / 86400)
    const h = Math.floor((sec % 86400) / 3600)
    const m = Math.floor((sec % 3600) / 60)
    return `${d}D, ${h}H, ${m}M`
  }

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-[#f2f7f4] via-[#f7fafc] to-[#eef4f8] text-slate-600 text-sm">
        <Loader2 className="w-5 h-5 animate-spin mr-2 text-emerald-600" /> Memuat Web Panel...
      </div>
    )
  }

  if (needsSetup || !user) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-[#eef6f1] via-[#f8fafc] to-[#eaf2f8] p-4">
        {!needsSetup && forgotStep === 'request' ? (
          <form onSubmit={handleForgotPassword} className="glass-panel w-full max-w-sm rounded-3xl p-7 space-y-4">
            <div className="flex items-center gap-3">
              <img src="/logo.svg" alt="NusaPanel" className="h-10 w-10 rounded-2xl shadow-sm" />
              <div>
                <h1 className="text-lg font-semibold text-slate-800">Lupa Password</h1>
                <p className="text-xs text-slate-500">Kirim kode reset via SMTP Relay</p>
              </div>
            </div>
            {authError && <div className="text-xs text-rose-700 bg-rose-50 border border-rose-200 rounded-xl px-3 py-2">{authError}</div>}
            {authNotice && <div className="text-xs text-emerald-700 bg-emerald-50 border border-emerald-200 rounded-xl px-3 py-2">{authNotice}</div>}
            <input type="email" placeholder="Alamat Email Akun" value={forgotEmail} onChange={(e) => setForgotEmail(e.target.value)} required className="glass-input w-full rounded-xl px-3.5 py-2.5 text-sm text-slate-800" />
            <button type="submit" className="w-full rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-sm py-2.5 shadow-sm transition">Kirim Kode Reset</button>
            <button type="button" onClick={() => { setForgotStep(''); setAuthError(''); setAuthNotice('') }} className="w-full text-xs text-slate-500 hover:text-slate-700">Kembali ke Login</button>
          </form>
        ) : !needsSetup && forgotStep === 'reset' ? (
          <form onSubmit={handleResetPassword} className="glass-panel w-full max-w-sm rounded-3xl p-7 space-y-4">
            <div className="flex items-center gap-3">
              <img src="/logo.svg" alt="NusaPanel" className="h-10 w-10 rounded-2xl shadow-sm" />
              <div>
                <h1 className="text-lg font-semibold text-slate-800">Reset Password</h1>
                <p className="text-xs text-slate-500">Masukkan kode 6 digit dari email Anda</p>
              </div>
            </div>
            {authError && <div className="text-xs text-rose-700 bg-rose-50 border border-rose-200 rounded-xl px-3 py-2">{authError}</div>}
            {authNotice && <div className="text-xs text-emerald-700 bg-emerald-50 border border-emerald-200 rounded-xl px-3 py-2">{authNotice}</div>}
            <div className="space-y-3">
              <input type="email" placeholder="Email" value={forgotEmail} onChange={(e) => setForgotEmail(e.target.value)} required className="glass-input w-full rounded-xl px-3.5 py-2.5 text-sm text-slate-800" />
              <input type="text" placeholder="Kode 6 Digit" value={resetCode} onChange={(e) => setResetCode(e.target.value)} required className="glass-input w-full rounded-xl px-3.5 py-2.5 text-sm text-slate-800" />
              <input type="password" placeholder="Password Baru (min 8 karakter)" value={resetNewPass} onChange={(e) => setResetNewPass(e.target.value)} required className="glass-input w-full rounded-xl px-3.5 py-2.5 text-sm text-slate-800" />
            </div>
            <button type="submit" className="w-full rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-sm py-2.5 shadow-sm transition">Simpan Password Baru</button>
            <button type="button" onClick={() => { setForgotStep(''); setAuthError(''); setAuthNotice('') }} className="w-full text-xs text-slate-500 hover:text-slate-700">Kembali ke Login</button>
          </form>
        ) : (
          <form onSubmit={needsSetup ? handleSetup : handleLogin} className="glass-panel w-full max-w-sm rounded-3xl p-7 space-y-4">
            <div className="flex items-center gap-3">
              <img src="/logo.svg" alt="NusaPanel" className="h-10 w-10 rounded-2xl shadow-sm" />
              <div>
                <h1 className="text-lg font-semibold text-slate-800">{needsSetup ? 'Setup Awal SuperAdmin' : 'Masuk ke NusaPanel'}</h1>
                <p className="text-xs text-slate-500">{needsSetup ? 'Buat akun administrator utama.' : 'Multi-Engine Control Panel'}</p>
              </div>
            </div>
            {authError && <div className="text-xs text-rose-700 bg-rose-50 border border-rose-200 rounded-xl px-3 py-2">{authError}</div>}
            {authNotice && <div className="text-xs text-emerald-700 bg-emerald-50 border border-emerald-200 rounded-xl px-3 py-2">{authNotice}</div>}
            <div className="space-y-3">
              <input type="text" placeholder={needsSetup ? 'Username' : 'Username atau Email'} value={username} onChange={(e) => setUsername(e.target.value)} required className="glass-input w-full rounded-xl px-3.5 py-2.5 text-sm text-slate-800 focus:outline-none focus:ring-2 focus:ring-emerald-500/40" />
              {needsSetup && <input type="email" placeholder="Email" value={email} onChange={(e) => setEmail(e.target.value)} required className="glass-input w-full rounded-xl px-3.5 py-2.5 text-sm text-slate-800 focus:outline-none focus:ring-2 focus:ring-emerald-500/40" />}
              <div>
                {!needsSetup && (
                  <div className="flex justify-end mb-1">
                    <button type="button" onClick={() => { setForgotStep('request'); setAuthError(''); setAuthNotice('') }} className="text-[11px] text-emerald-700 hover:underline">Lupa password?</button>
                  </div>
                )}
                <div className="relative">
                  <input type={showPass ? 'text' : 'password'} placeholder="Password (min 8 karakter)" value={password} onChange={(e) => setPassword(e.target.value)} required className="glass-input w-full rounded-xl px-3.5 py-2.5 pr-10 text-sm text-slate-800 focus:outline-none focus:ring-2 focus:ring-emerald-500/40" />
                  <button type="button" onClick={() => setShowPass(!showPass)} className="absolute right-3 top-2.5 text-slate-400 hover:text-slate-600" aria-label="Toggle password">
                    {showPass ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                  </button>
                </div>
              </div>
              {!needsSetup && loginOpts.captcha_mode === 'builtin' && (
                <div className="rounded-xl bg-white/75 border border-slate-200/80 p-3 space-y-2">
                  <div className="flex items-center justify-between text-xs">
                    <span className="font-semibold text-slate-700">Verifikasi Keamanan: <span className="text-emerald-700 font-mono">{loginOpts.question}</span></span>
                    <button type="button" onClick={loadLoginOptions} className="text-slate-400 hover:text-emerald-600" title="Muat ulang soal"><RefreshCw className="w-3.5 h-3.5" /></button>
                  </div>
                  <input type="text" placeholder="Jawaban angka..." value={captchaToken} onChange={(e) => setCaptchaToken(e.target.value)} required className="glass-input w-full rounded-lg px-3 py-1.5 text-xs text-slate-800" />
                </div>
              )}
              {!needsSetup && (loginOpts.captcha_mode === 'turnstile' || loginOpts.captcha_mode === 'recaptcha') && (
                <div className="rounded-xl bg-white/75 border border-slate-200/80 p-3 space-y-1.5 text-xs">
                  <div className="font-semibold text-slate-700">CAPTCHA ({loginOpts.captcha_mode === 'turnstile' ? 'Cloudflare Turnstile' : 'Google reCAPTCHA'}) Aktif</div>
                  <input type="text" placeholder="Tempel response token CAPTCHA" value={captchaToken} onChange={(e) => setCaptchaToken(e.target.value)} required className="glass-input w-full rounded-lg px-3 py-1.5 text-xs text-slate-800" />
                  <div className="text-[10px] text-slate-500">Site Key: <span className="font-mono">{loginOpts.site_key || '-'}</span></div>
                </div>
              )}
            </div>
            <button type="submit" className="w-full rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-sm py-2.5 shadow-sm transition">
              {needsSetup ? 'Simpan & Lanjutkan' : 'Masuk'}
            </button>
          </form>
        )}
      </div>
    )
  }

  const fwSvc = servicesList.find((s) => s.id === 'firewalld')

  return (
    <div className="relative flex min-h-screen bg-gradient-to-br from-[#f2f7f4] via-[#f8fafc] to-[#eaf2f8] text-slate-800 overflow-x-hidden">
      {/* Subtle Apple-style ambient blobs */}
      <div className="pointer-events-none fixed -top-24 -left-24 h-96 w-96 rounded-full bg-emerald-200/30 blur-3xl" />
      <div className="pointer-events-none fixed top-1/3 -right-24 h-96 w-96 rounded-full bg-sky-200/30 blur-3xl" />

      {/* Glass Sidebar */}
      <aside className="glass-sidebar relative z-10 w-64 p-4 flex flex-col shrink-0">
        <div className="flex items-center gap-2.5 px-2 py-2.5 mb-3">
          <img src="/logo.svg" alt="NusaPanel" className="h-9 w-9 rounded-xl shadow-sm" />
          <div>
            <div className="text-sm font-bold tracking-tight text-slate-900">NusaPanel</div>
            <div className="text-[11px] text-slate-500">Server Control Panel</div>
          </div>
        </div>

        {/* Search menu */}
        <div className="relative mb-3">
          <Search className="w-3.5 h-3.5 text-slate-400 absolute left-3 top-2.5" />
          <input
            type="text"
            value={menuQuery}
            onChange={(e) => setMenuQuery(e.target.value)}
            placeholder="Search menu..."
            className="glass-input w-full rounded-xl pl-8 pr-3 py-1.5 text-xs text-slate-700 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-emerald-500/30"
          />
        </div>

        {/* Server Info Widget */}
        <div className="glass-panel rounded-xl p-2.5 mb-4 flex items-center gap-2.5">
          <div className="h-8 w-8 rounded-lg bg-emerald-100 text-emerald-700 flex items-center justify-center shrink-0">
            <Server className="w-4 h-4" />
          </div>
          <div className="min-w-0">
            <div className="text-[11px] font-semibold text-slate-800 truncate">{sysInfo ? `${sysInfo.os} ${sysInfo.os_version}` : 'Connecting...'}</div>
            <div className="text-[10px] text-slate-500">Uptime: {formatUptime(sysInfo?.uptime_sec)}</div>
          </div>
        </div>

        {/* Grouped Navigation */}
        <nav className="space-y-4 flex-1 overflow-y-auto">
          {navGroups.map((group) => {
            const filtered = group.items.filter((i) => i.label.toLowerCase().includes(menuQuery.toLowerCase()))
            if (filtered.length === 0) return null
            return (
              <div key={group.title}>
                <div className="px-2.5 mb-1 text-[10px] font-semibold tracking-wider text-slate-400">{group.title}</div>
                <div className="space-y-0.5">
                  {filtered.map((item) => {
                    const Icon = item.icon
                    const isActive = active === item.id
                    return (
                      <button
                        key={item.id}
                        onClick={() => setActive(item.id)}
                        className={`w-full flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-medium transition ${
                          isActive
                            ? 'bg-emerald-500/15 text-emerald-800 font-semibold shadow-[inset_0_0_0_1px_rgba(16,185,129,0.25)]'
                            : 'text-slate-600 hover:bg-white/70 hover:text-slate-900'
                        }`}
                      >
                        <Icon className={`w-4 h-4 shrink-0 ${isActive ? 'text-emerald-600' : 'text-slate-400'}`} />
                        <span className="truncate">{item.label}</span>
                      </button>
                    )
                  })}
                </div>
              </div>
            )
          })}
        </nav>

        <div className="mt-4 pt-3 border-t border-slate-200/80 space-y-2">
          <div className="text-[11px] text-slate-600 px-2 flex items-center justify-between gap-1">
            <span className="font-semibold truncate">{user.username} <span className="text-[10px] font-normal text-slate-400">({user.role})</span></span>
            <div className="flex items-center gap-1">
              <button
                type="button"
                onClick={() => { setSelfPassMsg(''); setShowPassModal(true) }}
                title="Ubah Password Akun"
                className="p-1.5 rounded-lg bg-white/80 border border-slate-200 text-slate-600 hover:text-emerald-700 hover:border-emerald-300 transition"
              >
                <KeyRound className="w-3.5 h-3.5" />
              </button>
              <button onClick={handleLogout} className="p-1.5 rounded-lg bg-white/80 border border-slate-200 text-slate-400 hover:text-rose-600 hover:border-rose-200 transition" title="Keluar">
                <LogOut className="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
          <div className="px-2 flex items-center justify-between text-[10px] text-slate-400">
            <span>NusaPanel v1.0.38</span>
            <span className="inline-flex items-center gap-1 text-emerald-600 font-medium">● Online</span>
          </div>
          <div className="text-[10px] text-emerald-700 px-2 flex items-center gap-1.5">
            <Lock className="w-3 h-3" />
            <span>PrivSep Socket Active</span>
          </div>
        </div>
      </aside>

      {/* Main Content */}
      <main className="relative z-10 flex-1 p-6 max-w-6xl">
        {/* Top Bar */}
        <header className="glass-panel rounded-2xl px-5 py-3.5 mb-6 flex flex-wrap items-center justify-between gap-3">
          <div>
            <div className="text-[10px] font-semibold tracking-wider text-slate-400 uppercase">SERVER CONTROL PANEL</div>
            <h1 className="text-lg font-bold text-slate-900">{allNavItems.find((n) => n.id === active)?.label}</h1>
          </div>
          <div className="flex items-center gap-2">
            {busyKey && (
              <div className="inline-flex items-center gap-1.5 text-xs px-3 py-1.5 rounded-full bg-sky-100 text-sky-700 border border-sky-200 font-medium">
                <Loader2 className="w-3.5 h-3.5 animate-spin" />
                <span>Memproses...</span>
              </div>
            )}
            <button
              onClick={() => setShowWizard(true)}
              className="text-xs px-3.5 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold shadow-sm transition"
            >
              {wizardRunning ? '⏳ Menginstall... (Lihat Log)' : '✨ Setup Server Otomatis'}
            </button>
            <button onClick={handleLogout} className="text-xs px-3 py-1.5 rounded-xl border border-slate-200 bg-white/80 hover:bg-white text-slate-700 font-medium">
              Logout
            </button>
          </div>
        </header>

        {/* DASHBOARD OVERVIEW */}
        {active === 'overview' && (
          <div className="space-y-6">
            <div>
              <h2 className="text-2xl font-bold text-slate-900">Welcome back, {user.username}</h2>
              <p className="text-xs text-slate-500 mt-0.5">AlmaLinux 9+ & Ubuntu 22.04+ • Multi-Engine (Nginx / Apache) • PHP 8.2+ • Node.js • Go/Rust</p>
            </div>

            {/* Quick Actions Row */}
            <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
              {[
                { id: 'websites', title: 'Create Website', sub: 'Nginx / Apache', icon: Globe },
                { id: 'apps', title: 'App Runtimes', sub: 'Node / Go / Rust', icon: Terminal },
                { id: 'databases', title: 'Multi-DB', sub: 'MariaDB / PG / SQLite', icon: Database },
                { id: 'files', title: 'File Manager', sub: 'Upload & Edit', icon: FolderOpen },
                { id: 'services', title: 'Services & PHP', sub: 'Config & Update', icon: Settings },
              ].map((q) => {
                const Icon = q.icon
                return (
                  <button key={q.id} onClick={() => setActive(q.id)} className="glass-panel rounded-2xl p-3.5 flex items-center gap-3 text-left hover:scale-[1.01] transition">
                    <div className="h-9 w-9 rounded-xl bg-emerald-100 text-emerald-700 flex items-center justify-center shrink-0">
                      <Icon className="w-4 h-4" />
                    </div>
                    <div className="min-w-0">
                      <div className="text-xs font-semibold text-slate-800 truncate">{q.title}</div>
                      <div className="text-[11px] text-slate-500 truncate">{q.sub}</div>
                    </div>
                  </button>
                )
              })}
            </div>

            {/* Telemetry Overview */}
            <div className="glass-panel rounded-2xl p-5 space-y-4">
              <div className="text-xs font-bold tracking-wider text-slate-500">OVERVIEW</div>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div className="rounded-xl bg-white/70 border border-slate-200/70 p-4">
                  <div className="flex justify-between items-center text-xs text-slate-500 mb-2">
                    <span className="font-semibold flex items-center gap-1.5"><Cpu className="w-3.5 h-3.5 text-emerald-600" /> CPU CORES</span>
                    <span className="text-base font-bold text-emerald-600">{sysInfo?.cpu_cores || 1} Cores</span>
                  </div>
                  <div className="h-2 rounded-full bg-slate-200 overflow-hidden"><div className="h-full bg-emerald-500 w-1/3 rounded-full" /></div>
                  <div className="text-[11px] text-slate-500 mt-2">Arch: {sysInfo?.arch || 'amd64'} • Host: {sysInfo?.hostname || '-'}</div>
                </div>

                <div className="rounded-xl bg-white/70 border border-slate-200/70 p-4">
                  <div className="flex justify-between items-center text-xs text-slate-500 mb-2">
                    <span className="font-semibold">MEMORY USAGE</span>
                    <span className="text-base font-bold text-emerald-600">({Math.round(sysInfo?.mem_percent || 0)}%)</span>
                  </div>
                  <div className="h-2 rounded-full bg-slate-200 overflow-hidden">
                    <div className="h-full bg-emerald-500 rounded-full" style={{ width: `${Math.min(100, Math.round(sysInfo?.mem_percent || 0))}%` }} />
                  </div>
                  <div className="text-[11px] text-slate-500 mt-2">{sysInfo?.mem_used_mb || 0} MB used of {sysInfo?.mem_total_mb || 0} MB</div>
                </div>

                <div className="rounded-xl bg-white/70 border border-slate-200/70 p-4">
                  <div className="flex justify-between items-center text-xs text-slate-500 mb-2">
                    <span className="font-semibold flex items-center gap-1.5"><HardDrive className="w-3.5 h-3.5 text-emerald-600" /> DISK USAGE</span>
                    <span className="text-base font-bold text-emerald-600">({Math.round(sysInfo?.disk_percent || 0)}%)</span>
                  </div>
                  <div className="h-2 rounded-full bg-slate-200 overflow-hidden">
                    <div className="h-full bg-emerald-500 rounded-full" style={{ width: `${Math.min(100, Math.round(sysInfo?.disk_percent || 0))}%` }} />
                  </div>
                  <div className="text-[11px] text-slate-500 mt-2">{sysInfo?.disk_free_gb || 0} GB remaining out of {sysInfo?.disk_total_gb || 0} GB</div>
                </div>
              </div>
              {agentError && <div className="text-xs text-amber-600">{agentError}</div>}
            </div>

            {/* Insights */}
            <div className="glass-panel rounded-2xl p-5 space-y-4">
              <div className="text-xs font-bold tracking-wider text-slate-500">INSIGHTS</div>
              <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
                {[
                  { label: 'Users', val: insights.users, icon: Users },
                  { label: 'Websites', val: insights.websites, icon: Globe },
                  { label: 'Databases', val: insights.databases, icon: Database },
                  { label: 'App Runtimes', val: insights.apps, icon: Terminal },
                  { label: 'Firewall Rules', val: insights.firewall_rules, icon: Shield },
                ].map((c) => {
                  const Icon = c.icon
                  return (
                    <div key={c.label} className="rounded-xl bg-white/75 border border-slate-200/70 p-4">
                      <div className="h-8 w-8 rounded-lg bg-emerald-100 text-emerald-700 flex items-center justify-center mb-3"><Icon className="w-4 h-4" /></div>
                      <div className="text-2xl font-bold text-slate-900">{c.val}</div>
                      <div className="text-xs text-slate-500">{c.label}</div>
                    </div>
                  )
                })}
              </div>
            </div>
          </div>
        )}

        {/* WEBSITES LIST & MANAGE */}
        {active === 'websites' && !managedSite && (
          <div className="space-y-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h2 className="text-lg font-bold text-slate-900">List Websites</h2>
                <p className="text-xs text-slate-500">Kelola, pantau SSL, edit file, atau ubah versi PHP setiap website.</p>
              </div>
              {(user?.role === 'superadmin' || user?.role === 'reseller') && (
                <button onClick={() => setShowCreateSite(!showCreateSite)} className="rounded-xl bg-orange-500 hover:bg-orange-400 text-white font-semibold text-xs px-4 py-2 shadow-sm">
                  {showCreateSite ? 'Tutup Form' : '+ Create Website'}
                </button>
              )}
            </div>

            {siteMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{siteMsg}</div>}

            {showCreateSite && (
              <form onSubmit={handleCreateWebsite} className="glass-panel rounded-2xl p-5 space-y-4">
                <h3 className="text-sm font-bold text-slate-800">Tambah Website Baru (Multi-Engine)</h3>
                <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
                  <input type="text" placeholder="Domain (mis. niagapulse.id)" value={siteDomain} onChange={(e) => setSiteDomain(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800" />
                  <select value={siteEngine} onChange={(e) => setSiteEngine(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800">
                    <option value="nginx">Engine: Nginx</option>
                    <option value="apache">Engine: Apache</option>
                  </select>
                  <select value={siteRuntime} onChange={(e) => setSiteRuntime(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800">
                    <option value="php">Runtime: PHP 8.2+</option>
                    <option value="nodejs">Runtime: Node.js (Proxy)</option>
                    <option value="static">Runtime: Static HTML</option>
                  </select>
                  {siteRuntime === 'php' ? (
                    <select value={siteRuntimeVer} onChange={(e) => setSiteRuntimeVer(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800">
                      <option value="8.2">PHP 8.2</option>
                      <option value="8.3">PHP 8.3</option>
                      <option value="8.4">PHP 8.4</option>
                    </select>
                  ) : siteRuntime === 'nodejs' ? (
                    <input type="number" placeholder="Port App (3000)" value={siteProxyPort} onChange={(e) => setSiteProxyPort(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800" />
                  ) : <div />}
                </div>
                {user?.role === 'superadmin' && usersList.length > 0 && (
                  <div className="flex flex-wrap items-center gap-2 text-xs">
                    <span className="text-slate-500 font-medium">Pemilik Akun:</span>
                    <select value={siteOwnerId} onChange={(e) => setSiteOwnerId(e.target.value)} className="glass-input rounded-xl px-3 py-1.5 text-xs text-slate-800">
                      <option value="">Akun Sendiri ({user.username})</option>
                      {usersList.filter((usr) => usr.id !== user.id).map((usr) => (
                        <option key={usr.id} value={usr.id}>{usr.username} ({usr.role})</option>
                      ))}
                    </select>
                  </div>
                )}
                <div className="rounded-xl bg-slate-50/80 border border-slate-200/80 p-3 space-y-2">
                  <div className="text-[11px] font-bold text-slate-700">Limit Resource Website <span className="font-normal text-emerald-700">(0 = Unlimited / Tidak Dibatasi)</span></div>
                  <div className="grid grid-cols-2 md:grid-cols-4 gap-2.5 text-xs">
                    <div>
                      <label className="text-[10px] text-slate-500 block mb-1">Storage Limit (MB)</label>
                      <input type="number" min={0} value={siteQuotaStorageMB} onChange={(e) => setSiteQuotaStorageMB(e.target.value)} className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs" />
                    </div>
                    <div>
                      <label className="text-[10px] text-slate-500 block mb-1">Bandwidth (GB)</label>
                      <input type="number" min={0} value={siteQuotaBWGB} onChange={(e) => setSiteQuotaBWGB(e.target.value)} className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs" />
                    </div>
                    <div>
                      <label className="text-[10px] text-slate-500 block mb-1">RAM PHP (MB)</label>
                      <input type="number" min={0} value={siteLimitRAMMB} onChange={(e) => setSiteLimitRAMMB(e.target.value)} className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs" />
                    </div>
                    <div>
                      <label className="text-[10px] text-slate-500 block mb-1">CPU Limit (%)</label>
                      <input type="number" min={0} value={siteLimitCPUPct} onChange={(e) => setSiteLimitCPUPct(e.target.value)} className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs" />
                    </div>
                  </div>
                </div>
                <div className="flex flex-wrap items-center gap-4 pt-1 text-xs">
                  <label className="inline-flex items-center gap-2 text-slate-700 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={siteAutoDB || siteAutoApp === 'wordpress'}
                      disabled={siteAutoApp === 'wordpress'}
                      onChange={(e) => setSiteAutoDB(e.target.checked)}
                    />
                    <span>Buat Database MariaDB Otomatis (Pop-up Kredensial)</span>
                  </label>
                  {siteRuntime === 'php' && (
                    <div className="inline-flex items-center gap-2">
                      <span className="text-slate-500">Auto-Install CMS:</span>
                      <select
                        value={siteAutoApp}
                        onChange={(e) => {
                          setSiteAutoApp(e.target.value)
                          if (e.target.value === 'wordpress') setSiteAutoDB(true)
                        }}
                        className="glass-input rounded-xl px-3 py-1.5 text-xs text-slate-800"
                      >
                        <option value="">Kosong (Manual)</option>
                        <option value="wordpress">WordPress Resmi (Auto DB)</option>
                      </select>
                    </div>
                  )}
                </div>
                <button type="submit" disabled={busyKey === 'website.create'} className="inline-flex items-center gap-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white font-semibold text-xs px-4 py-2 shadow-sm">
                  {busyKey === 'website.create' && <Loader2 className="w-3.5 h-3.5 animate-spin" />}
                  {busyKey === 'website.create' ? 'Memproses Website & DB...' : 'Buat Website'}
                </button>
              </form>
            )}

            <div className="glass-panel rounded-2xl p-4 space-y-3">
              <div className="relative">
                <Search className="w-3.5 h-3.5 text-slate-400 absolute left-3 top-2.5" />
                <input type="text" placeholder="Search domain..." value={siteSearch} onChange={(e) => setSiteSearch(e.target.value)} className="glass-input w-full rounded-xl pl-8 pr-3 py-2 text-xs" />
              </div>

              {websites.filter((w) => w.domain.toLowerCase().includes(siteSearch.toLowerCase())).length === 0 ? (
                <p className="text-xs text-slate-500 py-4 text-center">Belum ada website terdaftar.</p>
              ) : (
                <div className="space-y-2.5">
                  {websites
                    .filter((w) => w.domain.toLowerCase().includes(siteSearch.toLowerCase()))
                    .map((w) => (
                      <div key={w.id} className="flex flex-wrap items-center justify-between gap-3 rounded-xl bg-white/85 border border-slate-200/80 px-4 py-3 text-xs">
                        <div className="flex flex-wrap items-center gap-2.5">
                          <span className="font-bold text-slate-900 text-sm">{w.domain}</span>
                          <span className={`px-2 py-0.5 rounded-full text-[10px] font-bold ${w.ssl_enabled ? 'bg-emerald-100 text-emerald-700' : 'bg-amber-100 text-amber-700'}`}>
                            {w.ssl_enabled ? `🔒 ${w.ssl_provider === 'custom' ? 'CUSTOM SSL' : 'SECURE'}` : '⚠ NO SSL'}
                          </span>
                          <span className="px-2 py-0.5 rounded-full bg-sky-100 text-sky-700 font-medium">{w.web_engine}</span>
                          <span className="px-2 py-0.5 rounded-full bg-slate-100 text-slate-700 font-medium">{w.runtime_type} {w.runtime_version}</span>
                          <span className="px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 text-[10px] font-semibold">
                            {(!w.quota_storage_mb && !w.quota_bw_gb && !w.limit_ram_mb && !w.limit_cpu_pct)
                              ? '∞ Unlimited'
                              : `Disk:${w.quota_storage_mb || '∞'}MB • BW:${w.quota_bw_gb || '∞'}GB • RAM:${w.limit_ram_mb || '∞'}MB • CPU:${w.limit_cpu_pct || '∞'}%`}
                          </span>
                          {w.status === 'suspended' && <span className="px-2 py-0.5 rounded-full bg-rose-100 text-rose-700 font-bold">SUSPENDED</span>}
                        </div>
                        <div className="flex flex-wrap items-center gap-1.5">
                          <button onClick={() => { setManagedSite(w); setSiteTab('overview'); setSslMsg(''); setEditLimits({ quota_storage_mb: w.quota_storage_mb || 0, quota_bw_gb: w.quota_bw_gb || 0, limit_ram_mb: w.limit_ram_mb || 0, limit_cpu_pct: w.limit_cpu_pct || 0 }); loadSiteUsage(w.domain) }} className="px-3 py-1.5 rounded-lg bg-orange-500 hover:bg-orange-400 text-white font-semibold">Manage</button>
                          <button onClick={() => openMembersModal(w.domain)} className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-700 hover:bg-emerald-100 font-medium" title="Berikan hak akses domain ini ke user lain">
                            <Users className="w-3.5 h-3.5" /> Akses
                          </button>
                          <button onClick={() => { setActive('files'); loadFiles(`${w.domain}/public_html`) }} className="px-3 py-1.5 rounded-lg bg-white border border-slate-200 text-slate-700 hover:bg-slate-50">Filemanager</button>
                          <button onClick={() => handleToggleSiteStatus(w)} className="px-3 py-1.5 rounded-lg bg-white border border-slate-200 text-slate-700 hover:bg-slate-50">{w.status === 'active' ? 'Suspend' : 'Activate'}</button>
                          <button onClick={() => handleDeleteWebsite(w.domain, w.web_engine)} className="px-3 py-1.5 rounded-lg bg-rose-50 border border-rose-200 text-rose-600 hover:bg-rose-100">Delete</button>
                        </div>
                      </div>
                    ))}
                </div>
              )}
            </div>
          </div>
        )}

        {/* WEBSITE MANAGE VIEW */}
        {active === 'websites' && managedSite && (
          <div className="space-y-5">
            <button onClick={() => setManagedSite(null)} className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-600 hover:text-slate-900">
              <ArrowLeft className="w-3.5 h-3.5" /> Kembali ke List Websites
            </button>

            <div className="rounded-2xl bg-emerald-100/70 border border-emerald-200 p-5 flex flex-wrap items-center justify-between gap-3">
              <div>
                <h2 className="text-xl font-bold text-slate-900">{managedSite.domain}</h2>
                <div className="text-xs text-slate-600 mt-1 flex items-center gap-2">
                  <span className="text-emerald-700 font-semibold">● {managedSite.status}</span>
                  <span>• {managedSite.web_engine}</span>
                  <span>• {managedSite.runtime_type} {managedSite.runtime_version}</span>
                  <span>• {managedSite.ssl_enabled ? '🔒 SSL Active' : 'No SSL'}</span>
                </div>
              </div>
              <a href={`http://${managedSite.domain}`} target="_blank" rel="noreferrer" className="rounded-xl bg-emerald-700 text-white font-semibold text-xs px-4 py-2">
                Visit Site ↗
              </a>
            </div>

            <div className="flex flex-wrap gap-2 glass-panel rounded-2xl p-2">
              {[
                { id: 'overview', label: 'Overview' },
                { id: 'ssl', label: 'SSL & Auto-Renew' },
                { id: 'config', label: 'Config & Change PHP' },
                { id: 'limits', label: 'Resource Limits' },
              ].map((t) => (
                <button
                  key={t.id}
                  onClick={() => setSiteTab(t.id)}
                  className={`px-4 py-2 rounded-xl text-xs font-semibold transition ${siteTab === t.id ? 'bg-emerald-700 text-white' : 'text-slate-600 hover:bg-white/70'}`}
                >
                  {t.label}
                </button>
              ))}
              <button onClick={() => { setActive('files'); loadFiles(`${managedSite.domain}/public_html`) }} className="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-white/70">
                File Manager ↗
              </button>
              <button
                onClick={() => { setSiteTab('apps'); setSiteAppMsg('') }}
                className={`px-4 py-2 rounded-xl text-xs font-semibold transition ${siteTab === 'apps' ? 'bg-emerald-700 text-white' : 'text-slate-600 hover:bg-white/70'}`}
              >
                Apps (Auto-Install)
              </button>
            </div>

            {siteTab === 'overview' && (
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <button onClick={() => setSiteTab('config')} className="glass-panel rounded-2xl p-4 text-left hover:scale-[1.01] transition">
                  <div className="font-bold text-sm text-slate-800">Change PHP / Config</div>
                  <div className="text-xs text-slate-500 mt-1">Ubah versi PHP (8.2 / 8.3 / 8.4)</div>
                </button>
                <button onClick={() => { setActive('files'); loadFiles(`${managedSite.domain}/public_html`) }} className="glass-panel rounded-2xl p-4 text-left hover:scale-[1.01] transition">
                  <div className="font-bold text-sm text-slate-800">File Manager</div>
                  <div className="text-xs text-slate-500 mt-1">Browse, upload & edit files</div>
                </button>
                <button onClick={() => setSiteTab('ssl')} className="glass-panel rounded-2xl p-4 text-left hover:scale-[1.01] transition">
                  <div className="font-bold text-sm text-slate-800">SSL Certificates</div>
                  <div className="text-xs text-slate-500 mt-1">Let's Encrypt Free & Custom Paid SSL</div>
                </button>
              </div>
            )}

            {siteTab === 'config' && (
              <div className="space-y-4">
                <div className="glass-panel rounded-2xl p-5 space-y-3">
                  <div>
                    <h3 className="text-sm font-bold text-slate-800">Document Root Mode — {managedSite.domain}</h3>
                    <p className="text-[11px] text-slate-500 mt-0.5">
                      Path aktif: <code className="font-mono bg-slate-100 px-1.5 py-0.5 rounded">{managedSite.doc_root}</code>
                    </p>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <button
                      type="button"
                      onClick={() => handleSetSiteDocRoot('standard')}
                      disabled={!!busyKey}
                      className={`px-4 py-2 rounded-xl text-xs font-semibold border transition ${
                        !String(managedSite.doc_root || '').endsWith('/public')
                          ? 'bg-emerald-600 text-white border-emerald-600'
                          : 'bg-white text-slate-700 border-slate-200 hover:bg-slate-50'
                      }`}
                    >
                      Standard (public_html) — WordPress / PHP / HTML
                    </button>
                    <button
                      type="button"
                      onClick={() => handleSetSiteDocRoot('laravel')}
                      disabled={!!busyKey}
                      className={`px-4 py-2 rounded-xl text-xs font-semibold border transition ${
                        String(managedSite.doc_root || '').endsWith('/public')
                          ? 'bg-emerald-600 text-white border-emerald-600'
                          : 'bg-white text-slate-700 border-slate-200 hover:bg-slate-50'
                      }`}
                    >
                      Laravel Mode (public_html/public)
                    </button>
                  </div>
                </div>

                <div className="glass-panel rounded-2xl p-5 space-y-3">
                  <h3 className="text-sm font-bold text-slate-800">Change PHP Version — {managedSite.domain}</h3>
                  {siteMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{siteMsg}</div>}
                  <div className="flex gap-2">
                    {['8.2', '8.3', '8.4'].map((v) => (
                      <button key={v} onClick={() => handleChangeSitePHP(managedSite.domain, managedSite.web_engine, v)} className="px-4 py-2 rounded-xl bg-emerald-600 text-white font-semibold text-xs">
                        Set PHP {v}
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            )}

            {siteTab === 'limits' && (
              <div className="glass-panel rounded-2xl p-5 space-y-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <h3 className="text-sm font-bold text-slate-800">Resource Limits & Usage — {managedSite.domain}</h3>
                    <p className="text-[11px] text-slate-500">Atur nilai <strong>0</strong> untuk mode <strong>Unlimited / Tidak Dibatasi</strong>.</p>
                  </div>
                  <button type="button" onClick={() => loadSiteUsage(managedSite.domain)} className="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-700 hover:bg-slate-50">
                    <RefreshCw className="w-3.5 h-3.5 inline mr-1" /> Cek Pemakaian
                  </button>
                </div>

                {siteUsage && (
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
                    <div className="rounded-xl bg-white/80 border border-slate-200 p-3.5 space-y-1.5">
                      <div className="flex justify-between font-semibold text-slate-700">
                        <span>Storage Terpakai</span>
                        <span>{Number(siteUsage.storage_used_mb || 0).toFixed(2)} MB / {siteUsage.quota_storage_mb > 0 ? `${siteUsage.quota_storage_mb} MB` : '∞ Unlimited'}</span>
                      </div>
                      <div className="h-2 rounded-full bg-slate-100 overflow-hidden">
                        <div className="h-full bg-emerald-500" style={{ width: siteUsage.quota_storage_mb > 0 ? `${Math.min(100, (siteUsage.storage_used_mb / siteUsage.quota_storage_mb) * 100)}%` : '15%' }} />
                      </div>
                    </div>
                    <div className="rounded-xl bg-white/80 border border-slate-200 p-3.5 space-y-1.5">
                      <div className="flex justify-between font-semibold text-slate-700">
                        <span>Estimasi Bandwidth</span>
                        <span>{Number(siteUsage.bw_used_gb || 0).toFixed(3)} GB / {siteUsage.quota_bw_gb > 0 ? `${siteUsage.quota_bw_gb} GB` : '∞ Unlimited'}</span>
                      </div>
                      <div className="h-2 rounded-full bg-slate-100 overflow-hidden">
                        <div className="h-full bg-sky-500" style={{ width: siteUsage.quota_bw_gb > 0 ? `${Math.min(100, (siteUsage.bw_used_gb / siteUsage.quota_bw_gb) * 100)}%` : '10%' }} />
                      </div>
                    </div>
                  </div>
                )}

                {(user?.role === 'superadmin' || user?.role === 'reseller') && (
                  <form onSubmit={handleSaveSiteLimits} className="space-y-3 pt-1">
                    <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
                      <div>
                        <label className="text-[11px] font-medium text-slate-600 block mb-1">Storage Limit (MB, 0=∞)</label>
                        <input type="number" min={0} value={editLimits.quota_storage_mb} onChange={(e) => setEditLimits({ ...editLimits, quota_storage_mb: e.target.value })} className="glass-input w-full rounded-xl px-3 py-2 text-xs" />
                      </div>
                      <div>
                        <label className="text-[11px] font-medium text-slate-600 block mb-1">Bandwidth (GB, 0=∞)</label>
                        <input type="number" min={0} value={editLimits.quota_bw_gb} onChange={(e) => setEditLimits({ ...editLimits, quota_bw_gb: e.target.value })} className="glass-input w-full rounded-xl px-3 py-2 text-xs" />
                      </div>
                      <div>
                        <label className="text-[11px] font-medium text-slate-600 block mb-1">RAM PHP (MB, 0=∞)</label>
                        <input type="number" min={0} value={editLimits.limit_ram_mb} onChange={(e) => setEditLimits({ ...editLimits, limit_ram_mb: e.target.value })} className="glass-input w-full rounded-xl px-3 py-2 text-xs" />
                      </div>
                      <div>
                        <label className="text-[11px] font-medium text-slate-600 block mb-1">CPU Limit (%, 0=∞)</label>
                        <input type="number" min={0} value={editLimits.limit_cpu_pct} onChange={(e) => setEditLimits({ ...editLimits, limit_cpu_pct: e.target.value })} className="glass-input w-full rounded-xl px-3 py-2 text-xs" />
                      </div>
                    </div>
                    <button type="submit" disabled={!!busyKey} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-5 py-2">
                      Simpan & Terapkan Limit Resource
                    </button>
                  </form>
                )}
              </div>
            )}

            {siteTab === 'ssl' && (
              <div className="space-y-5">
                {sslMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{sslMsg}</div>}
                <form onSubmit={(e) => handleIssueLetsEncrypt(e, managedSite.domain, managedSite.doc_root)} className="glass-panel rounded-2xl p-5 space-y-3">
                  <h3 className="text-sm font-bold text-slate-800">Free SSL — Let's Encrypt + Auto Renewal</h3>
                  <input type="email" placeholder={`Email admin (default: ${user.email})`} value={sslEmail} onChange={(e) => setSslEmail(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs" />
                  <label className="flex items-center gap-2 text-xs text-slate-700">
                    <input type="checkbox" checked={sslAutoRenew} onChange={(e) => setSslAutoRenew(e.target.checked)} />
                    <span>Aktifkan Auto-Renewal (Cron harian Certbot)</span>
                  </label>
                  <button type="submit" className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Issue Free SSL</button>
                </form>

                <form onSubmit={(e) => handleUploadCustomSSL(e, managedSite.domain)} className="glass-panel rounded-2xl p-5 space-y-3">
                  <h3 className="text-sm font-bold text-slate-800">Upload Sertifikat SSL Berbayar / Custom</h3>
                  <textarea rows={4} placeholder="Paste Certificate (.crt / .pem) — -----BEGIN CERTIFICATE-----" value={sslCertPEM} onChange={(e) => setSslCertPEM(e.target.value)} required className="glass-input w-full rounded-xl p-2.5 font-mono text-[11px]" />
                  <textarea rows={4} placeholder="Paste Private Key (.key) — -----BEGIN PRIVATE KEY-----" value={sslKeyPEM} onChange={(e) => setSslKeyPEM(e.target.value)} required className="glass-input w-full rounded-xl p-2.5 font-mono text-[11px]" />
                  <textarea rows={3} placeholder="CA Bundle / Intermediate (Opsional)" value={sslCABundle} onChange={(e) => setSslCABundle(e.target.value)} className="glass-input w-full rounded-xl p-2.5 font-mono text-[11px]" />
                  <button type="submit" className="rounded-xl bg-sky-600 text-white font-semibold text-xs px-4 py-2">Simpan & Pasang Custom SSL</button>
                </form>
              </div>
            )}

            {siteTab === 'apps' && (
              <div className="glass-panel rounded-2xl p-5 space-y-4">
                <div>
                  <h3 className="text-sm font-bold text-slate-800">Quick App Auto-Installer (Official Upstream Repo)</h3>
                  <p className="text-xs text-slate-500 mt-0.5">
                    Langsung mengunduh dari sumber resmi ke <code>{managedSite.doc_root}</code>
                  </p>
                </div>
                {siteAppMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{siteAppMsg}</div>}
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
                  <div className="rounded-2xl bg-white/85 border border-slate-200 p-4 flex flex-col justify-between space-y-3">
                    <div>
                      <div className="flex items-center justify-between">
                        <span className="font-bold text-sm text-slate-900">WordPress</span>
                        <span className="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-700 font-semibold">wordpress.org</span>
                      </div>
                      <p className="text-slate-500 mt-1">CMS paling populer. Diunduh langsung dari <code>wordpress.org/latest.tar.gz</code>.</p>
                    </div>
                    <button onClick={() => handleInstallSiteApp('wordpress', managedSite.doc_root)} disabled={busyKey === 'site.app.wordpress'} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold py-2">
                      {busyKey === 'site.app.wordpress' ? 'Menginstall...' : 'Install Now'}
                    </button>
                  </div>

                  <div className="rounded-2xl bg-white/85 border border-slate-200 p-4 flex flex-col justify-between space-y-3">
                    <div className="space-y-2">
                      <div className="flex items-center justify-between">
                        <span className="font-bold text-sm text-slate-900">Laravel</span>
                        <span className="px-2 py-0.5 rounded-full bg-rose-100 text-rose-700 font-semibold">github.com/laravel</span>
                      </div>
                      <p className="text-slate-500">Framework PHP modern dari repo resmi <code>laravel/laravel</code>.</p>
                      <select value={laravelVer} onChange={(e) => setLaravelVer(e.target.value)} className="glass-input w-full rounded-xl px-3 py-1.5 text-xs text-slate-800">
                        <option value="13.x">Laravel 13.x (Terbaru — Direkomendasikan)</option>
                        <option value="12.x">Laravel 12.x (Didukung — Direkomendasikan)</option>
                        <option value="11.x">Laravel 11.x (Tidak Direkomendasikan)</option>
                      </select>
                      {laravelVer === '11.x' ? (
                        <div className="rounded-xl bg-amber-50 border border-amber-200 px-3 py-2 text-[11px] text-amber-800">
                          ⚠️ <strong>Tidak direkomendasikan:</strong> Pastikan segera meng-upgrade ke versi <strong>12.x</strong> atau <strong>13.x</strong> yang lebih baru.
                        </div>
                      ) : (
                        <div className="rounded-xl bg-emerald-50 border border-emerald-200 px-3 py-2 text-[11px] text-emerald-800">
                          ✅ <strong>Direkomendasikan:</strong> Versi resmi yang masih didukung penuh dengan pembaruan keamanan aktif.
                        </div>
                      )}
                    </div>
                    <button onClick={() => handleInstallSiteApp('laravel', managedSite.doc_root)} disabled={busyKey === 'site.app.laravel'} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold py-2">
                      {busyKey === 'site.app.laravel' ? 'Menginstall...' : `Install Laravel ${laravelVer}`}
                    </button>
                  </div>

                  <div className="rounded-2xl bg-white/85 border border-slate-200 p-4 flex flex-col justify-between space-y-3">
                    <div>
                      <div className="flex items-center justify-between">
                        <span className="font-bold text-sm text-slate-900">Adminer (DB GUI)</span>
                        <span className="px-2 py-0.5 rounded-full bg-sky-100 text-sky-700 font-semibold">adminer.org</span>
                      </div>
                      <p className="text-slate-500 mt-1">Import/Export SQL ringan (MariaDB, PostgreSQL, SQLite) ke <code>/adminer.php</code>.</p>
                    </div>
                    <button onClick={() => handleInstallSiteApp('adminer', managedSite.doc_root)} disabled={busyKey === 'site.app.adminer'} className="rounded-xl bg-sky-600 hover:bg-sky-500 text-white font-semibold py-2">
                      {busyKey === 'site.app.adminer' ? 'Menginstall...' : 'Install Now'}
                    </button>
                  </div>

                  <div className="rounded-2xl bg-white/85 border border-slate-200 p-4 flex flex-col justify-between space-y-3">
                    <div>
                      <div className="flex items-center justify-between">
                        <span className="font-bold text-sm text-slate-900">Git Repository Deploy</span>
                        <span className="px-2 py-0.5 rounded-full bg-amber-100 text-amber-700 font-semibold">Git Clone</span>
                      </div>
                      <input type="url" placeholder="https://github.com/user/repo.git" value={siteGitURL} onChange={(e) => setSiteGitURL(e.target.value)} className="glass-input w-full rounded-xl px-3 py-1.5 mt-2 text-xs" />
                    </div>
                    <button onClick={() => handleInstallSiteApp('git', managedSite.doc_root)} disabled={busyKey === 'site.app.git' || !siteGitURL} className="rounded-xl bg-orange-500 hover:bg-orange-400 disabled:opacity-50 text-white font-semibold py-2">
                      {busyKey === 'site.app.git' ? 'Cloning...' : 'Clone Repo'}
                    </button>
                  </div>
                </div>
              </div>
            )}
          </div>
        )}

        {/* GLOBAL SSL CERTIFICATES MENU */}
        {active === 'ssl' && (
          <div className="space-y-5">
            <form onSubmit={handleEnablePanelSSL} className="glass-panel rounded-2xl p-5 space-y-3 border border-emerald-200/70">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h2 className="text-sm font-bold text-slate-800">Free SSL untuk Akses NusaPanel (Port :8443)</h2>
                  <p className="text-[11px] text-slate-500">Pilih domain dari daftar website Anda untuk mengamankan panel ini dengan HTTPS tanpa mengganggu port 80/443.</p>
                </div>
                <span className={`px-2.5 py-1 rounded-full text-xs font-semibold ${panelSslStatus.enabled ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-600'}`}>
                  {panelSslStatus.enabled ? `● HTTPS Aktif (${panelSslStatus.domain}:8443)` : '○ HTTP Polos (:8443)'}
                </span>
              </div>
              {panelSslMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{panelSslMsg}</div>}
              <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
                <select value={panelSslDomain} onChange={(e) => setPanelSslDomain(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-slate-800">
                  <option value="">-- Pilih Domain untuk NusaPanel --</option>
                  {websites.map((w) => <option key={w.id} value={w.domain}>{w.domain}</option>)}
                </select>
                <input type="email" placeholder={`Email Let's Encrypt (default: ${user.email})`} value={panelSslEmail} onChange={(e) => setPanelSslEmail(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-slate-800" />
                <div className="flex gap-2">
                  <button type="submit" disabled={!!busyKey || !panelSslDomain} className="flex-1 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white font-semibold px-4 py-2">
                    {busyKey === 'panel.ssl.enable' ? 'Memproses SSL...' : (panelSslStatus.enabled ? 'Perbarui SSL Panel' : 'Aktifkan Free SSL Panel')}
                  </button>
                  {panelSslStatus.enabled && (
                    <button type="button" disabled={!!busyKey} onClick={handleDisablePanelSSL} className="rounded-xl bg-rose-50 hover:bg-rose-100 text-rose-700 border border-rose-200 font-semibold px-3 py-2">
                      Matikan
                    </button>
                  )}
                </div>
              </div>
            </form>

            <div className="glass-panel rounded-2xl p-5 space-y-3">
              <h2 className="text-sm font-bold text-slate-800">SSL Certificate Management (Website)</h2>
              <select value={sslTargetDomain} onChange={(e) => setSslTargetDomain(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs">
                <option value="">-- Pilih Website --</option>
                {websites.map((w) => <option key={w.id} value={w.domain}>{w.domain}</option>)}
              </select>
            </div>
            {sslTargetDomain && (
              <div className="space-y-5">
                {sslMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{sslMsg}</div>}
                <form onSubmit={(e) => handleIssueLetsEncrypt(e, sslTargetDomain, websites.find((x) => x.domain === sslTargetDomain)?.doc_root || '')} className="glass-panel rounded-2xl p-5 space-y-3">
                  <h3 className="text-sm font-bold text-slate-800">Free SSL — Let's Encrypt + Auto Renewal</h3>
                  <input type="email" placeholder={`Email admin (default: ${user.email})`} value={sslEmail} onChange={(e) => setSslEmail(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs" />
                  <label className="flex items-center gap-2 text-xs text-slate-700">
                    <input type="checkbox" checked={sslAutoRenew} onChange={(e) => setSslAutoRenew(e.target.checked)} />
                    <span>Aktifkan Auto-Renewal (Cron harian Certbot)</span>
                  </label>
                  <button type="submit" className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Issue Free SSL</button>
                </form>

                <form onSubmit={(e) => handleUploadCustomSSL(e, sslTargetDomain)} className="glass-panel rounded-2xl p-5 space-y-3">
                  <h3 className="text-sm font-bold text-slate-800">Upload / Update Sertifikat SSL Berbayar (Premium / Custom)</h3>
                  <textarea rows={4} placeholder="Paste Certificate (.crt / .pem)" value={sslCertPEM} onChange={(e) => setSslCertPEM(e.target.value)} required className="glass-input w-full rounded-xl p-2.5 font-mono text-[11px]" />
                  <textarea rows={4} placeholder="Paste Private Key (.key)" value={sslKeyPEM} onChange={(e) => setSslKeyPEM(e.target.value)} required className="glass-input w-full rounded-xl p-2.5 font-mono text-[11px]" />
                  <textarea rows={3} placeholder="CA Bundle (Opsional)" value={sslCABundle} onChange={(e) => setSslCABundle(e.target.value)} className="glass-input w-full rounded-xl p-2.5 font-mono text-[11px]" />
                  <button type="submit" className="rounded-xl bg-sky-600 text-white font-semibold text-xs px-4 py-2">Simpan & Update Premium / Custom SSL</button>
                </form>
              </div>
            )}

            <div className="glass-panel rounded-2xl p-5 space-y-3">
              <h3 className="text-sm font-bold text-slate-800">Daftar Status SSL Website</h3>
              {websites.length === 0 ? (
                <p className="text-xs text-slate-500">Belum ada website terdaftar.</p>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-xs">
                    <thead>
                      <tr className="border-b border-slate-200/80 text-slate-500">
                        <th className="py-2 pr-3 font-semibold">Domain</th>
                        <th className="py-2 pr-3 font-semibold">Engine</th>
                        <th className="py-2 pr-3 font-semibold">Status SSL</th>
                        <th className="py-2 pr-3 font-semibold">Tipe Sertifikat</th>
                        <th className="py-2 font-semibold text-right">Aksi</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                      {websites.map((w) => {
                        const isFree = w.ssl_enabled && w.ssl_provider === 'letsencrypt'
                        const isPremium = w.ssl_enabled && w.ssl_provider === 'custom'
                        return (
                          <tr key={w.id}>
                            <td className="py-2.5 pr-3 font-semibold text-slate-800">{w.domain}</td>
                            <td className="py-2.5 pr-3 text-slate-600">{w.web_engine}</td>
                            <td className="py-2.5 pr-3">
                              {w.ssl_enabled ? (
                                <span className="px-2.5 py-0.5 rounded-full bg-emerald-100 text-emerald-700 font-semibold">● Aktif</span>
                              ) : (
                                <span className="px-2.5 py-0.5 rounded-full bg-slate-100 text-slate-500">○ Belum Aktif</span>
                              )}
                            </td>
                            <td className="py-2.5 pr-3">
                              {isFree ? (
                                <span className="px-2.5 py-0.5 rounded-full bg-sky-100 text-sky-700 font-medium">
                                  Free Let's Encrypt{w.ssl_auto_renew ? ' (Auto-Renew)' : ''}
                                </span>
                              ) : isPremium ? (
                                <span className="px-2.5 py-0.5 rounded-full bg-amber-100 text-amber-800 font-medium">
                                  Premium / Custom SSL
                                </span>
                              ) : (
                                <span className="text-slate-400">—</span>
                              )}
                            </td>
                            <td className="py-2.5 text-right">
                              <button
                                type="button"
                                onClick={() => {
                                  setSslTargetDomain(w.domain)
                                  setSslMsg('')
                                  window.scrollTo({ top: 0, behavior: 'smooth' })
                                }}
                                className="px-3 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold"
                              >
                                {w.ssl_enabled ? 'Update SSL / Premium' : 'Pasang SSL'}
                              </button>
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>
        )}

        {/* SERVICES & PHP */}
        {active === 'services' && (
          <div className="space-y-6">
            {user?.role === 'superadmin' && (
              <form onSubmit={handleSaveTimezone} className="glass-panel rounded-2xl p-5 space-y-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <Clock className="w-4 h-4 text-emerald-600" />
                    <div>
                      <h2 className="text-sm font-bold text-slate-800">Zona Waktu & Jam Server (Superadmin)</h2>
                      <p className="text-[11px] text-slate-500">
                        Aktif: <span className="font-mono font-semibold text-slate-700">{serverActiveTz || '—'}</span>
                        {serverTimeNow && <> • Jam Server: <span className="font-mono font-semibold text-emerald-700">{serverTimeNow}</span></>}
                      </p>
                    </div>
                  </div>
                  <button type="button" onClick={loadServerTimezone} className="inline-flex items-center gap-1 rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-[11px] font-medium text-slate-600 hover:bg-slate-50">
                    <RefreshCw className="w-3 h-3" /> Refresh Jam
                  </button>
                </div>
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3 items-center">
                  <select value={serverTz} onChange={(e) => setServerTz(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800 md:col-span-2">
                    {POPULAR_TIMEZONES.map((t) => (
                      <option key={t.id} value={t.id}>{t.label}</option>
                    ))}
                    <option value="__custom__">Custom Zona Waktu IANA Lainnya...</option>
                  </select>
                  {serverTz === '__custom__' ? (
                    <input type="text" placeholder="Contoh: Asia/Seoul" value={serverTzCustom} onChange={(e) => setServerTzCustom(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800 font-mono" />
                  ) : (
                    <label className="flex items-center gap-2 text-xs text-slate-700 px-2">
                      <input type="checkbox" checked={serverNtp} onChange={(e) => setServerNtp(e.target.checked)} className="rounded border-slate-300 text-emerald-600" />
                      Sinkronisasi NTP Otomatis
                    </label>
                  )}
                </div>
                {serverTz === '__custom__' && (
                  <label className="flex items-center gap-2 text-xs text-slate-700">
                    <input type="checkbox" checked={serverNtp} onChange={(e) => setServerNtp(e.target.checked)} className="rounded border-slate-300 text-emerald-600" />
                    Sinkronisasi NTP Otomatis
                  </label>
                )}
                <button type="submit" disabled={!!busyKey} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white font-semibold text-xs px-4 py-2">
                  {busyKey === 'sys.timezone' ? 'Menyimpan...' : 'Simpan Zona Waktu Server'}
                </button>
              </form>
            )}
            <div className="glass-panel rounded-2xl p-5 space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 className="text-sm font-bold text-slate-800">Kontrol & Installer Layanan Sistem</h2>
                <div className="flex flex-wrap gap-2">
                  <button onClick={() => handleInstallModule('nodejs')} className="px-3 py-1.5 rounded-xl bg-sky-100 text-sky-700 font-medium text-xs">Install Node.js</button>
                  <button onClick={() => handleInstallModule('adminer')} className="px-3 py-1.5 rounded-xl bg-emerald-100 text-emerald-700 font-medium text-xs">Install Adminer</button>
                  <button onClick={handleUpgradeSystem} className="px-3 py-1.5 rounded-xl bg-violet-100 text-violet-700 font-medium text-xs">Update Paket Linux</button>
                  <button onClick={handleCheckPanelUpdate} className="px-3 py-1.5 rounded-xl bg-amber-100 text-amber-800 font-medium text-xs">Cek Update NusaPanel</button>
                </div>
              </div>
              {svcMsg && (
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">
                  <span>{svcMsg}</span>
                  {panelUpdateInfo?.has_update && (
                    <button
                      type="button"
                      disabled={!!busyKey}
                      onClick={handleApplyPanelUpdate}
                      className="px-3 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold"
                    >
                      {busyKey === 'sys.applyUpdate' ? 'Mengupdate...' : `Update Sekarang ke ${panelUpdateInfo.latest_version}`}
                    </button>
                  )}
                </div>
              )}
              <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
                {servicesList.map((svc) => (
                  <div key={svc.id} className="flex items-center justify-between rounded-xl bg-white/80 border border-slate-200/80 px-3.5 py-2.5">
                    <div>
                      <div className="text-slate-800 font-semibold">{svc.label}</div>
                      <div className="text-[11px] text-slate-500">{svc.installed ? (svc.active ? '● Running' : '○ Stopped') : 'Not Installed'}</div>
                    </div>
                    <div className="flex gap-1.5">
                      {!svc.installed ? (
                        <button onClick={() => handleInstallModule(svc.id)} className="px-2.5 py-1 rounded-lg bg-emerald-600 text-white font-semibold">Install</button>
                      ) : (
                        <>
                          <button onClick={() => handleServiceControl(svc.id, 'start')} className="px-2.5 py-1 rounded-lg bg-emerald-100 text-emerald-700 font-medium">Start</button>
                          <button onClick={() => handleServiceControl(svc.id, 'restart')} className="px-2.5 py-1 rounded-lg bg-sky-100 text-sky-700 font-medium">Restart</button>
                          <button onClick={() => handleServiceControl(svc.id, 'stop')} className="px-2.5 py-1 rounded-lg bg-rose-100 text-rose-700 font-medium">Stop</button>
                        </>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <form onSubmit={handleSavePhpConfig} className="glass-panel rounded-2xl p-5 space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h2 className="text-sm font-bold text-slate-800">Konfigurasi PHP Utama (Web GUI)</h2>
                  <p className="text-[11px] text-slate-500">Versi terdeteksi: {phpVersions.length > 0 ? phpVersions.join(', ') : 'Belum ada PHP 8.2+'}</p>
                </div>
                <div className="flex items-center gap-2">
                  {!phpVersions.includes(phpCfgVer) && (
                    <button type="button" onClick={() => handleInstallModule('php' + phpCfgVer)} className="px-3 py-1.5 rounded-xl bg-emerald-600 text-white font-semibold text-xs">
                      Install PHP {phpCfgVer}
                    </button>
                  )}
                  <select value={phpCfgVer} onChange={(e) => { setPhpCfgVer(e.target.value); loadPhpConfig(e.target.value); loadPhpExtensions(e.target.value) }} className="glass-input rounded-xl px-3 py-1.5 text-xs text-slate-800">
                    <option value="8.2">PHP 8.2</option>
                    <option value="8.3">PHP 8.3</option>
                    <option value="8.4">PHP 8.4</option>
                  </select>
                </div>
              </div>
              {phpMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{phpMsg}</div>}
              <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
                <label className="space-y-1"><span className="text-slate-600 font-medium">memory_limit</span>
                  <select value={phpMem} onChange={(e) => setPhpMem(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-slate-800">
                    {['128M', '256M', '512M', '1024M', '2048M'].map((v) => <option key={v} value={v}>{v}</option>)}
                  </select>
                </label>
                <label className="space-y-1"><span className="text-slate-600 font-medium">upload_max_filesize</span>
                  <select value={phpUpload} onChange={(e) => setPhpUpload(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-slate-800">
                    {['16M', '32M', '64M', '128M', '256M', '512M'].map((v) => <option key={v} value={v}>{v}</option>)}
                  </select>
                </label>
                <label className="space-y-1"><span className="text-slate-600 font-medium">post_max_size</span>
                  <select value={phpPost} onChange={(e) => setPhpPost(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-slate-800">
                    {['16M', '32M', '64M', '128M', '256M', '512M'].map((v) => <option key={v} value={v}>{v}</option>)}
                  </select>
                </label>
                <label className="space-y-1"><span className="text-slate-600 font-medium">max_execution_time (detik)</span>
                  <input type="number" value={phpExec} onChange={(e) => setPhpExec(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-slate-800" />
                </label>
                <label className="space-y-1"><span className="text-slate-600 font-medium">max_input_vars</span>
                  <input type="number" value={phpVars} onChange={(e) => setPhpVars(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-slate-800" />
                </label>
              </div>
              <button type="submit" className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-4 py-2">Simpan & Reload PHP {phpCfgVer}</button>
            </form>

            <div className="glass-panel rounded-2xl p-5 space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h2 className="text-sm font-bold text-slate-800">Ekstensi PHP {phpCfgVer} (Grafik, PDF, Cetak, Cache & Integrasi)</h2>
                  <p className="text-[11px] text-slate-500">Ekstensi inti (gd, imagick, intl, bcmath, opcache, exif, soap) otomatis terpasang saat instalasi PHP baru; kelola ekstensi tambahan di sini.</p>
                </div>
                <input
                  type="text"
                  placeholder="Cari ekstensi (mis. gd, imagick, redis)..."
                  value={phpExtSearch}
                  onChange={(e) => setPhpExtSearch(e.target.value)}
                  className="glass-input rounded-xl px-3 py-1.5 text-xs text-slate-800 w-64"
                />
              </div>
              {phpExtMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{phpExtMsg}</div>}
              <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5 text-xs">
                {phpExts
                  .filter((ex) => {
                    const q = phpExtSearch.trim().toLowerCase()
                    if (!q) return true
                    return ex.name.toLowerCase().includes(q) || ex.category.toLowerCase().includes(q) || ex.description.toLowerCase().includes(q)
                  })
                  .map((ex) => (
                    <div key={ex.name} className="flex items-center justify-between gap-3 rounded-xl bg-white/80 border border-slate-200/80 px-3.5 py-2.5">
                      <div className="min-w-0">
                        <div className="flex items-center gap-2">
                          <span className="font-mono font-bold text-slate-800">{ex.name}</span>
                          <span className="px-2 py-0.5 rounded-full text-[10px] bg-slate-100 text-slate-600">{ex.category}</span>
                          <span className={`text-[10px] font-semibold ${ex.installed ? 'text-emerald-600' : 'text-slate-400'}`}>
                            {ex.installed ? '● Installed' : '○ Not Installed'}
                          </span>
                        </div>
                        <div className="text-[11px] text-slate-500 mt-0.5">{ex.description}</div>
                      </div>
                      <button
                        type="button"
                        disabled={!!busyKey}
                        onClick={() => handleTogglePhpExt(ex.name, ex.installed)}
                        className={`shrink-0 px-3 py-1.5 rounded-lg font-semibold text-xs transition ${
                          ex.installed
                            ? 'bg-rose-50 text-rose-700 hover:bg-rose-100 border border-rose-200'
                            : 'bg-emerald-600 text-white hover:bg-emerald-500'
                        }`}
                      >
                        {busyKey === `php.ext.${ex.name}` ? 'Proses...' : (ex.installed ? 'Uninstall' : 'Install')}
                      </button>
                    </div>
                  ))}
              </div>
            </div>
          </div>
        )}

        {/* APPS */}
        {active === 'apps' && (
          <div className="space-y-6">
            <form onSubmit={handleCreateApp} className="glass-panel rounded-2xl p-5 space-y-4">
              <h2 className="text-sm font-bold text-slate-800">Deploy App Daemon (Node.js / Go / Rust via systemd)</h2>
              {appMsg && <div className={`text-xs px-3 py-2 rounded-xl border ${appErr ? 'bg-rose-50 border-rose-200 text-rose-800' : 'bg-emerald-50 border-emerald-200 text-emerald-800'}`}>{appMsg}</div>}
              <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
                <select value={appWebsiteId || (websites[0]?.id ? String(websites[0].id) : '')} onChange={(e) => {
                  const sid = e.target.value
                  setAppWebsiteId(sid)
                  const site = websites.find((w) => String(w.id) === sid)
                  if (site && !appWorkDir) setAppWorkDir(site.doc_root || '')
                }} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800">
                  {websites.length === 0 ? <option value="">Belum ada website</option> : websites.map((w) => (
                    <option key={w.id} value={w.id}>{w.domain}</option>
                  ))}
                </select>
                <input type="text" placeholder="Nama App (mis. niagapulse-wa)" value={appName} onChange={(e) => setAppName(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800" />
                <select value={appRuntime} onChange={(e) => setAppRuntime(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800">
                  <option value="nodejs">Node.js (WA Gateway / API)</option>
                  <option value="go">Go Binary</option>
                  <option value="rust">Rust Binary</option>
                </select>
                <input type="number" placeholder="Port (3001)" value={appPort} onChange={(e) => setAppPort(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800" />
                <input type="text" placeholder={websites[0]?.doc_root ? `${websites[0].doc_root}/wa-gateway` : '/home/admin/web/domain/public_html/app'} value={appWorkDir} onChange={(e) => setAppWorkDir(e.target.value)} required className="glass-input md:col-span-2 rounded-xl px-3 py-2 text-xs text-slate-800" />
                <input type="text" placeholder="Start Command (mis. /usr/bin/node server.js)" value={appStartCmd} onChange={(e) => setAppStartCmd(e.target.value)} required className="glass-input md:col-span-2 rounded-xl px-3 py-2 text-xs text-slate-800" />
              </div>
              <button type="submit" className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Buat Service App</button>
            </form>
            <div className="glass-panel rounded-2xl p-5 space-y-2">
              <h2 className="text-sm font-bold text-slate-800 mb-2">Daftar App Services</h2>
              {appsList.length === 0 ? <p className="text-xs text-slate-500">Belum ada app daemon.</p> : appsList.map((a) => (
                <div key={a.id} className="flex items-center justify-between rounded-xl bg-white/80 border border-slate-200/80 px-4 py-2.5 text-xs">
                  <div><span className="font-semibold text-slate-800">{a.name}</span><span className="text-slate-500 ml-2">:{a.port} • {a.runtime}</span></div>
                  <div className="flex gap-2">
                    <button onClick={() => handleAppControl(a.name, 'start')} className="px-2.5 py-1 rounded-lg bg-emerald-100 text-emerald-700">Start</button>
                    <button onClick={() => handleAppControl(a.name, 'restart')} className="px-2.5 py-1 rounded-lg bg-sky-100 text-sky-700">Restart</button>
                    <button onClick={() => handleAppControl(a.name, 'stop')} className="px-2.5 py-1 rounded-lg bg-rose-100 text-rose-700">Stop</button>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* DATABASES */}
        {active === 'databases' && (
          <div className="space-y-6">
            <form onSubmit={handleCreateDB} className="glass-panel rounded-2xl p-5 space-y-4">
              <h2 className="text-sm font-bold text-slate-800">Buat Database Baru (Multi-DB)</h2>
              {dbMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{dbMsg}</div>}
              <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
                <select value={dbEngine} onChange={(e) => setDbEngine(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800">
                  <option value="mariadb">MariaDB (+ Adminer)</option>
                  <option value="postgresql">PostgreSQL (+ Adminer)</option>
                  <option value="sqlite">SQLite (File DB + Adminer)</option>
                </select>
                <input type="text" placeholder="Nama DB" value={dbName} onChange={(e) => handleDbNameChange(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800" />
                <input type="text" placeholder="DB User (auto)" value={dbUser} onChange={(e) => { setDbUser(e.target.value); setDbUserTouched(true) }} required={dbEngine !== 'sqlite'} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800" />
                <div className="relative flex items-center">
                  <input type={showDbPass ? 'text' : 'password'} placeholder="Strong Password (auto)" value={dbPass} onChange={(e) => setDbPass(e.target.value)} required={dbEngine !== 'sqlite'} className="glass-input w-full rounded-xl px-3 py-2 pr-14 text-xs text-slate-800 font-mono" />
                  <button type="button" onClick={() => setShowDbPass(!showDbPass)} className="absolute right-8 text-slate-400 hover:text-slate-700" title={showDbPass ? 'Sembunyikan password' : 'Intip password'}>
                    {showDbPass ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
                  </button>
                  <button type="button" onClick={() => setDbPass(genStrongDbPass())} className="absolute right-2.5 text-emerald-600 hover:text-emerald-700" title="Generate strong password">
                    <RefreshCw className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
              <button type="submit" className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Buat Database</button>
            </form>
            <div className="glass-panel rounded-2xl p-5 space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 className="text-sm font-bold text-slate-800">Daftar Database & Akses Remote</h2>
                <div className="flex items-center gap-2 text-xs">
                  <span className="text-slate-500">Host Remote:</span>
                  <input type="text" value={dbRemoteHost} onChange={(e) => setDbRemoteHost(e.target.value)} className="glass-input w-28 rounded-lg px-2 py-1 text-xs" />
                  <button type="button" onClick={() => setShowAdminer(!showAdminer)} className="px-3 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold shadow-sm transition">
                    {showAdminer ? 'Tutup Database Studio' : 'Buka Database Studio (Import & Export SQL)'}
                  </button>
                </div>
              </div>
              {dbList.length === 0 ? <p className="text-xs text-slate-500">Belum ada database.</p> : dbList.map((d) => (
                <div key={d.id} className="flex items-center justify-between rounded-xl bg-white/80 border border-slate-200/80 px-4 py-2.5 text-xs">
                  <div><span className="font-semibold text-slate-800">{d.db_name} ({d.db_user})</span><span className="text-slate-500 ml-2">Host: {d.remote_enabled ? d.remote_host : 'localhost'}</span></div>
                  <div className="flex items-center gap-2">
                    <span className="px-2.5 py-0.5 rounded-full bg-sky-100 text-sky-700 font-medium">{d.engine}</span>
                    {d.engine === 'mariadb' && (d.remote_enabled ? (
                      <button onClick={() => handleToggleDbRemote(d, false)} className="px-2.5 py-1 rounded-lg bg-rose-100 text-rose-700">Tutup Remote</button>
                    ) : (
                      <button onClick={() => handleToggleDbRemote(d, true)} className="px-2.5 py-1 rounded-lg bg-emerald-100 text-emerald-700">Buka Remote</button>
                    ))}
                    {d.engine !== 'sqlite' && (
                      <button onClick={() => { setDbPassModal(d); setDbNewPassInput(genStrongDbPass()) }} className="px-2.5 py-1 rounded-lg bg-amber-50 border border-amber-200 text-amber-800 hover:bg-amber-100 font-medium">Ganti Pass</button>
                    )}
                    <button onClick={() => handleDeleteDB(d)} disabled={!!busyKey} className="px-2.5 py-1 rounded-lg bg-rose-600 hover:bg-rose-500 text-white font-semibold">Hapus</button>
                  </div>
                </div>
              ))}
            </div>
            {showAdminer && (
              <div className="glass-panel rounded-2xl p-4 space-y-2.5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <h3 className="text-sm font-bold text-slate-800">NusaPanel Database Studio — Kelola Tabel, Import &amp; Export SQL</h3>
                    <p className="text-[11px] text-slate-500">Masuk menggunakan DB User &amp; Password database Anda (Server: <code className="font-mono">localhost</code>).</p>
                  </div>
                  <button type="button" onClick={() => setShowAdminer(false)} className="px-3 py-1 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 text-xs font-semibold">Tutup</button>
                </div>
                <iframe src="/adminer/" title="NusaPanel Database Studio" className="w-full h-[680px] rounded-xl border border-slate-200 bg-white" />
              </div>
            )}
          </div>
        )}

        {/* FILE MANAGER & FTP */}
        {active === 'files' && (
          <div className="space-y-6">
            <div className="glass-panel rounded-2xl p-5 space-y-4">
              {/* Top Action Toolbar (inspired by CyberPanel light File Manager) */}
              <div className="flex flex-wrap items-center gap-2 pb-3 border-b border-slate-200/80">
                <button onClick={() => setShowUploadModal(true)} className="inline-flex items-center gap-1.5 rounded-xl bg-orange-500 hover:bg-orange-400 text-white font-semibold text-xs px-3.5 py-2 shadow-sm">
                  <Upload className="w-3.5 h-3.5" /> Upload
                </button>
                <button onClick={handleNewFilePrompt} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-slate-700 hover:bg-white"><FilePlus className="w-3.5 h-3.5" /> New File</button>
                <button onClick={handleNewFolderPrompt} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-slate-700 hover:bg-white"><FolderPlus className="w-3.5 h-3.5" /> New Folder</button>
                <button onClick={() => handleFileOp('delete')} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-rose-600 hover:bg-rose-50"><Trash2 className="w-3.5 h-3.5" /> Delete</button>
                <button onClick={() => handleFileOp('copy')} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-slate-700 hover:bg-white"><Copy className="w-3.5 h-3.5" /> Copy</button>
                <button onClick={() => handleFileOp('move')} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-slate-700 hover:bg-white"><Move className="w-3.5 h-3.5" /> Move</button>
                <button onClick={() => handleFileOp('rename')} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-slate-700 hover:bg-white"><Edit3 className="w-3.5 h-3.5" /> Rename</button>
                <button onClick={() => handleFileOp('edit')} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-slate-700 hover:bg-white"><Edit3 className="w-3.5 h-3.5" /> Edit</button>
                <button onClick={() => handleFileOp('compress')} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-slate-700 hover:bg-white"><Archive className="w-3.5 h-3.5" /> Compress</button>
                <button onClick={() => handleFileOp('extract')} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-slate-700 hover:bg-white"><Archive className="w-3.5 h-3.5" /> Extract</button>
                <button onClick={() => handleFileOp('chmod')} className="inline-flex items-center gap-1 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 text-xs text-slate-700 hover:bg-white"><KeyRound className="w-3.5 h-3.5" /> Permissions</button>
              </div>

              {fileMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{fileMsg}</div>}

              <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
                {/* Left Path Card */}
                <div className="rounded-xl bg-emerald-50/70 border border-emerald-200/70 p-3 space-y-2 h-fit">
                  <div className="text-[10px] font-bold text-emerald-800 tracking-wider">CURRENT PATH</div>
                  <div className="glass-input rounded-lg px-2.5 py-1.5 text-[11px] font-mono text-slate-700 break-all">
                    /home/{user.username}/web/{filePath}
                  </div>
                  <div className="flex gap-1.5 pt-1">
                    <button onClick={() => loadFiles('')} className="flex-1 inline-flex items-center justify-center gap-1 rounded-lg bg-white border border-slate-200 py-1.5 text-[11px] text-slate-700"><Home className="w-3 h-3" /> Home</button>
                    <button onClick={handleUpDir} disabled={!filePath} className="flex-1 inline-flex items-center justify-center gap-1 rounded-lg bg-white border border-slate-200 py-1.5 text-[11px] text-slate-700 disabled:opacity-40"><ArrowLeft className="w-3 h-3" /> Back</button>
                    <button type="button" onClick={() => loadFiles(filePath, true)} disabled={filesRefreshing} title="Refresh daftar file" className="inline-flex items-center justify-center gap-1 rounded-lg bg-white border border-slate-200 px-2.5 py-1.5 text-[11px] text-slate-700 hover:bg-slate-50 disabled:opacity-60">
                      <RefreshCw className={`w-3 h-3 ${filesRefreshing ? 'animate-spin text-emerald-600' : ''}`} />
                    </button>
                  </div>
                </div>

                {/* Right File Table */}
                <div className="md:col-span-3 overflow-x-auto rounded-xl border border-slate-200/80 bg-white/80">
                  <table className="w-full text-left text-xs">
                    <thead className="bg-emerald-50/90 text-[10px] font-bold uppercase tracking-wider text-slate-600">
                      <tr>
                        <th className="p-2.5 w-8"><input type="checkbox" checked={filesList.length > 0 && selectedFiles.length === filesList.length} onChange={(e) => setSelectedFiles(e.target.checked ? filesList.map((f) => f.name) : [])} /></th>
                        <th className="p-2.5">FILE NAME</th>
                        <th className="p-2.5">SIZE</th>
                        <th className="p-2.5">LAST MODIFIED</th>
                        <th className="p-2.5">PERMISSIONS</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                      {filesList.length === 0 ? (
                        <tr><td colSpan={5} className="p-4 text-center text-slate-400">Direktori kosong.</td></tr>
                      ) : filesList.map((f) => (
                        <tr key={f.name} className="hover:bg-emerald-50/40 transition">
                          <td className="p-2.5"><input type="checkbox" checked={selectedFiles.includes(f.name)} onChange={() => toggleSelectFile(f.name)} /></td>
                          <td className="p-2.5">
                            <button onClick={() => handleOpenEntry(f)} className="font-medium text-slate-800 hover:text-emerald-700 flex items-center gap-2">
                              <span>{f.is_dir ? '📁' : '📄'}</span>
                              <span>{f.name}</span>
                            </button>
                          </td>
                          <td className="p-2.5 text-slate-500">{f.size} B</td>
                          <td className="p-2.5 text-slate-500">{f.mod_time || '-'}</td>
                          <td className="p-2.5 font-mono text-[11px] text-slate-500">{f.perms || '-'}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>

            <form onSubmit={handleCreateFTP} className="glass-panel rounded-2xl p-5 space-y-3">
              <h2 className="text-sm font-bold text-slate-800">Buat Akun FTP (Pure-FTPd)</h2>
              {ftpMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{ftpMsg}</div>}
              <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                <input type="text" placeholder="Username FTP" value={ftpUser} onChange={(e) => setFtpUser(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800" />
                <input type="password" placeholder="Password FTP (min 8)" value={ftpPass} onChange={(e) => setFtpPass(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800" />
                <input type="text" placeholder="Folder Situs (opsional, mis. niagapulse.id)" value={ftpSubDir} onChange={(e) => setFtpSubDir(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800" />
              </div>
              <button type="submit" className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Buat Akun FTP</button>
            </form>
          </div>
        )}

        {/* BACKUP & RESTORE */}
        {active === 'backups' && (
          <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex flex-wrap gap-2">
                {[
                  { id: 'backups', label: 'Backup & Restore per Domain' },
                  { id: 'gdrive', label: 'Cloud & Google Drive' },
                  { id: 'schedule', label: 'Jadwal & Retensi' },
                ].map((t) => (
                  <button
                    key={t.id}
                    onClick={() => setBackupSubTab(t.id)}
                    className={`rounded-xl px-4 py-2 text-xs font-semibold transition ${
                      backupSubTab === t.id
                        ? 'bg-emerald-600 text-white shadow-sm'
                        : 'bg-white/80 border border-slate-200 text-slate-600 hover:bg-emerald-50'
                    }`}
                  >
                    {t.label}
                  </button>
                ))}
              </div>
              <div className={`text-[11px] font-semibold px-3 py-1.5 rounded-full border ${gdriveStatus.connected ? 'bg-emerald-50 border-emerald-200 text-emerald-700' : 'bg-slate-50 border-slate-200 text-slate-500'}`}>
                <Cloud className="w-3.5 h-3.5 inline mr-1" />
                {gdriveStatus.connected ? 'Google Drive Terhubung' : 'Google Drive Belum Terhubung'}
              </div>
            </div>

            {backupMsg && (
              <div className={`text-xs px-4 py-2.5 rounded-xl border ${backupMsg.startsWith('❌') || backupMsg.toLowerCase().includes('gagal') ? 'bg-rose-50 border-rose-200 text-rose-800' : 'bg-emerald-50 border-emerald-200 text-emerald-800'}`}>
                {backupMsg}
              </div>
            )}

            {backupSubTab === 'backups' && (
              <>
                <form onSubmit={handleCreateBackup} className="glass-panel rounded-2xl p-5 space-y-4">
                  <div className="flex items-center justify-between">
                    <div>
                      <h2 className="text-sm font-bold text-slate-800">Buat Backup Baru (public_html + Database)</h2>
                      <p className="text-[11px] text-slate-500">Pilih domain, cakupan data (Full, Files saja, atau DB saja), dan lokasi penyimpanan.</p>
                    </div>
                  </div>
                  <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Domain Website</label>
                      <select
                        value={backupDomain || (websites[0]?.domain || '')}
                        onChange={(e) => setBackupDomain(e.target.value)}
                        className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800"
                      >
                        {websites.length === 0 && <option value="">Belum ada website</option>}
                        {websites.map((w) => (
                          <option key={w.id} value={w.domain}>{w.domain}</option>
                        ))}
                      </select>
                    </div>
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Cakupan Backup</label>
                      <select value={backupScope} onChange={(e) => setBackupScope(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800">
                        <option value="full">Full (public_html + Database)</option>
                        <option value="files">Files Saja (public_html)</option>
                        <option value="db">Database Saja (.sql)</option>
                      </select>
                    </div>
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Tujuan Penyimpanan</label>
                      <select value={backupDest} onChange={(e) => setBackupDest(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800">
                        <option value="local">Lokal VPS (/opt/webpanel/backups)</option>
                        <option value="gdrive" disabled={!gdriveStatus.connected}>Google Drive {!gdriveStatus.connected ? '(Belum Terhubung)' : ''}</option>
                        <option value="both" disabled={!gdriveStatus.connected}>Lokal + Google Drive</option>
                      </select>
                    </div>
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Database (Opsional / Auto)</label>
                      <select value={backupDBName} onChange={(e) => setBackupDBName(e.target.value)} disabled={backupScope === 'files'} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800 disabled:opacity-50">
                        <option value="">Otomatis deteksi DB</option>
                        {(dbList || []).map((d) => (
                          <option key={d.id} value={d.db_name}>{d.db_name} ({d.engine})</option>
                        ))}
                      </select>
                    </div>
                  </div>
                  <button type="submit" disabled={!!busyKey || websites.length === 0} className="inline-flex items-center gap-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white font-semibold text-xs px-5 py-2.5">
                    {busyKey === 'backup.create' ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Archive className="w-3.5 h-3.5" />}
                    {busyKey === 'backup.create' ? 'Memproses Backup...' : 'Buat Backup Sekarang'}
                  </button>
                </form>

                <div className="glass-panel rounded-2xl p-5 space-y-3">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h2 className="text-sm font-bold text-slate-800">Daftar Backup Berdasarkan Domain</h2>
                    <div className="flex items-center gap-2">
                      <select
                        value={backupFilterDomain}
                        onChange={(e) => {
                          setBackupFilterDomain(e.target.value)
                          loadBackups(e.target.value)
                        }}
                        className="glass-input rounded-xl px-3 py-1.5 text-xs text-slate-800"
                      >
                        <option value="">Semua Domain</option>
                        {websites.map((w) => (
                          <option key={w.id} value={w.domain}>{w.domain}</option>
                        ))}
                      </select>
                      <button type="button" onClick={() => loadBackups(backupFilterDomain)} className="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-700 hover:bg-slate-50">
                        <RefreshCw className="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>

                  {backupsList.length === 0 ? (
                    <div className="rounded-xl border border-slate-200/80 bg-white/80 p-6 text-center text-xs text-slate-400">
                      Belum ada backup tersimpan.
                    </div>
                  ) : (
                    <div className="space-y-4">
                      {Object.entries(
                        backupsList.reduce((acc, item) => {
                          if (!acc[item.domain]) acc[item.domain] = []
                          acc[item.domain].push(item)
                          return acc
                        }, {})
                      ).map(([dom, items], idx) => {
                        const totalMB = (items.reduce((s, x) => s + (x.size_bytes || 0), 0) / 1024 / 1024).toFixed(2)
                        return (
                          <div key={dom} className="rounded-2xl border border-emerald-200/80 bg-white/90 overflow-hidden shadow-sm">
                            <div className="flex flex-wrap items-center justify-between gap-2 px-4 py-3 bg-gradient-to-r from-emerald-50 via-teal-50/60 to-white border-b border-emerald-100">
                              <div className="flex items-center gap-2.5">
                                <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-emerald-600 text-white">
                                  Domain #{idx + 1}
                                </span>
                                <Globe className="w-4 h-4 text-emerald-700" />
                                <span className="text-sm font-bold text-slate-800">{dom}</span>
                              </div>
                              <div className="flex flex-wrap items-center gap-2 text-[11px] text-slate-500">
                                <span className="px-2 py-0.5 rounded-lg bg-white border border-slate-200 font-mono text-[10px]">
                                  GDrive: NusaPanel Backups/{dom}
                                </span>
                                <span className="font-semibold text-emerald-700">
                                  {items.length} backup • {totalMB} MB
                                </span>
                              </div>
                            </div>
                            <div className="overflow-x-auto">
                              <table className="w-full text-left text-xs">
                                <thead className="bg-slate-50/90 text-[10px] font-bold uppercase tracking-wider text-slate-500">
                                  <tr>
                                    <th className="p-3">File Backup</th>
                                    <th className="p-3">Cakupan</th>
                                    <th className="p-3">Lokasi</th>
                                    <th className="p-3">Ukuran</th>
                                    <th className="p-3">Waktu</th>
                                    <th className="p-3 text-right">Aksi</th>
                                  </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100">
                                  {items.map((b) => (
                                    <tr key={b.id} className="hover:bg-emerald-50/40">
                                      <td className="p-3 font-mono text-[11px] text-slate-600">
                                        {b.file_path ? b.file_path.split('/').pop() : `gdrive-${b.domain}.tar.gz`}
                                        {b.db_name && <div className="text-[10px] text-emerald-700">DB: {b.db_name} ({b.db_engine})</div>}
                                      </td>
                                      <td className="p-3">
                                        <span className="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-slate-100 text-slate-700 uppercase">{b.scope}</span>
                                      </td>
                                      <td className="p-3">
                                        <span className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${b.destination === 'both' ? 'bg-indigo-100 text-indigo-700' : b.destination === 'gdrive' ? 'bg-sky-100 text-sky-700' : 'bg-emerald-100 text-emerald-700'}`}>
                                          {b.destination === 'both' ? 'Lokal + GDrive' : b.destination === 'gdrive' ? 'Google Drive' : 'Lokal'}
                                        </span>
                                      </td>
                                      <td className="p-3 text-slate-600">{(b.size_bytes / 1024 / 1024).toFixed(2)} MB</td>
                                      <td className="p-3 text-[11px] text-slate-500">{new Date(b.created_at).toLocaleString('id-ID')}</td>
                                      <td className="p-3 text-right space-x-1.5 whitespace-nowrap">
                                        {b.file_path && (
                                          <a href={`/api/v1/backups/download?id=${b.id}`} className="inline-flex items-center px-2.5 py-1 rounded-lg border border-slate-200 bg-white text-[11px] text-slate-700 hover:bg-slate-50">
                                            Unduh
                                          </a>
                                        )}
                                        <button
                                          type="button"
                                          onClick={() => handleRestoreBackup(b)}
                                          disabled={!!busyKey}
                                          className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-[11px] font-semibold"
                                        >
                                          <RotateCcw className="w-3 h-3" /> Restore
                                        </button>
                                        <button
                                          type="button"
                                          onClick={() => handleDeleteBackup(b)}
                                          disabled={!!busyKey}
                                          className="inline-flex items-center px-2 py-1 rounded-lg border border-rose-200 bg-rose-50 text-rose-700 text-[11px] hover:bg-rose-100"
                                        >
                                          <Trash2 className="w-3 h-3" />
                                        </button>
                                      </td>
                                    </tr>
                                  ))}
                                </tbody>
                              </table>
                            </div>
                          </div>
                        )
                      })}
                    </div>
                  )}
                </div>
              </>
            )}

            {backupSubTab === 'gdrive' && (
              <div className="glass-panel rounded-2xl p-5 space-y-4">
                <div>
                  <h2 className="text-sm font-bold text-slate-800">Google Drive OAuth2 Backup</h2>
                  <p className="text-xs text-slate-500 mt-0.5">
                    Menggunakan scope minimal <code className="bg-slate-100 px-1.5 py-0.5 rounded">drive.file</code>. Folder tujuan di Google Drive otomatis dipisah per domain: <code className="bg-emerald-50 text-emerald-700 px-1.5 py-0.5 rounded">NusaPanel Backups / &lt;domain&gt;</code>.
                  </p>
                </div>

                <div className="rounded-xl border border-sky-200 bg-sky-50/70 p-4 text-xs text-sky-900 space-y-2">
                  <div className="font-bold">Panduan Cepat Koneksi Google Drive:</div>
                  <ol className="list-decimal list-inside space-y-1">
                    <li>Buka Google Cloud Console → aktifkan <strong>Google Drive API</strong> → buat <strong>OAuth Client ID (Web Application)</strong>.</li>
                    <li>
                      Tambahkan <strong>Authorized Redirect URI</strong> berikut:
                      <div className="mt-1 flex items-center gap-2">
                        <code className="bg-white border border-sky-200 rounded-lg px-2.5 py-1 text-[11px] select-all">
                          {`${window.location.origin}/api/v1/backups/gdrive/callback`}
                        </code>
                        <button
                          type="button"
                          onClick={() => navigator.clipboard?.writeText(`${window.location.origin}/api/v1/backups/gdrive/callback`)}
                          className="px-2 py-1 rounded-lg bg-white border border-sky-200 text-[11px] font-semibold"
                        >
                          Copy URI
                        </button>
                      </div>
                    </li>
                    <li>Tempel <strong>Client ID</strong> dan <strong>Client Secret</strong> di bawah, lalu klik hubungkan.</li>
                  </ol>
                </div>

                <form onSubmit={handleConnectGDrive} className="space-y-3">
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Google Client ID</label>
                      <input type="text" placeholder="xxxx.apps.googleusercontent.com" value={gdriveClientId} onChange={(e) => setGdriveClientId(e.target.value)} required className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800" />
                    </div>
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Google Client Secret {gdriveStatus.configured ? '(Kosongkan jika tidak diubah)' : ''}</label>
                      <input type="password" placeholder="GOCSPX-..." value={gdriveClientSecret} onChange={(e) => setGdriveClientSecret(e.target.value)} required={!gdriveStatus.configured} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800" />
                    </div>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <button type="submit" disabled={!!busyKey} className="inline-flex items-center gap-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-5 py-2.5">
                      <Cloud className="w-3.5 h-3.5" /> Simpan & Hubungkan Google Drive
                    </button>
                    {gdriveStatus.connected && (
                      <button type="button" onClick={handleDisconnectGDrive} className="rounded-xl border border-rose-200 bg-rose-50 text-rose-700 font-semibold text-xs px-4 py-2.5">
                        Putuskan Google Drive
                      </button>
                    )}
                  </div>
                </form>
              </div>
            )}

            {backupSubTab === 'schedule' && (
              <div className="space-y-5">
                <form onSubmit={handleSaveSchedule} className="glass-panel rounded-2xl p-5 space-y-4">
                  <h2 className="text-sm font-bold text-slate-800">Penjadwalan & Retensi Otomatis</h2>
                  <label className="inline-flex items-center gap-2 text-xs font-medium text-slate-700 cursor-pointer">
                    <input type="checkbox" checked={schedEnabled} onChange={(e) => setSchedEnabled(e.target.checked)} />
                    Aktifkan Backup Terjadwal Otomatis untuk Domain ini
                  </label>
                  <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Domain</label>
                      <select value={schedDomain || (websites[0]?.domain || '')} onChange={(e) => setSchedDomain(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800">
                        {websites.map((w) => <option key={w.id} value={w.domain}>{w.domain}</option>)}
                      </select>
                    </div>
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Frekuensi</label>
                      <select value={schedFreq} onChange={(e) => setSchedFreq(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800">
                        <option value="hourly">Setiap Jam (Hourly)</option>
                        <option value="daily">Harian (Daily)</option>
                        <option value="weekly">Mingguan (Weekly)</option>
                      </select>
                    </div>
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Cakupan</label>
                      <select value={schedScope} onChange={(e) => setSchedScope(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800">
                        <option value="full">Full (public_html + DB)</option>
                        <option value="files">Files Saja</option>
                        <option value="db">Database Saja</option>
                      </select>
                    </div>
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Tujuan</label>
                      <select value={schedDest} onChange={(e) => setSchedDest(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800">
                        <option value="local">Lokal</option>
                        <option value="gdrive" disabled={!gdriveStatus.connected}>Google Drive</option>
                        <option value="both" disabled={!gdriveStatus.connected}>Lokal + Google Drive</option>
                      </select>
                    </div>
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Simpan Maks. Backup Lokal (0 = tanpa batas)</label>
                      <input type="number" min={0} value={schedKeepLocal} onChange={(e) => setSchedKeepLocal(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800" />
                    </div>
                    <div>
                      <label className="text-[11px] font-medium text-slate-600 block mb-1">Simpan Maks. Backup Cloud (0 = tanpa batas)</label>
                      <input type="number" min={0} value={schedKeepCloud} onChange={(e) => setSchedKeepCloud(e.target.value)} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800" />
                    </div>
                  </div>
                  <button type="submit" disabled={!!busyKey || websites.length === 0} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-5 py-2.5">
                    Simpan Jadwal Backup
                  </button>
                </form>

                <div className="glass-panel rounded-2xl p-5 space-y-3">
                  <h3 className="text-sm font-bold text-slate-800">Jadwal Aktif Per Domain</h3>
                  <div className="overflow-x-auto rounded-xl border border-slate-200/80 bg-white/80">
                    <table className="w-full text-left text-xs">
                      <thead className="bg-emerald-50/90 text-[10px] font-bold uppercase tracking-wider text-slate-600">
                        <tr>
                          <th className="p-3">Domain</th>
                          <th className="p-3">Status</th>
                          <th className="p-3">Frekuensi</th>
                          <th className="p-3">Cakupan</th>
                          <th className="p-3">Tujuan</th>
                          <th className="p-3">Retensi</th>
                          <th className="p-3">Terakhir Jalan</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-slate-100">
                        {backupSchedules.length === 0 ? (
                          <tr><td colSpan={7} className="p-4 text-center text-slate-400">Belum ada jadwal backup otomatis.</td></tr>
                        ) : backupSchedules.map((sc) => (
                          <tr key={sc.id}>
                            <td className="p-3 font-semibold text-slate-800">{sc.domain}</td>
                            <td className="p-3">
                              <span className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${sc.enabled ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-500'}`}>
                                {sc.enabled ? 'Aktif' : 'Nonaktif'}
                              </span>
                            </td>
                            <td className="p-3 uppercase text-[11px]">{sc.frequency}</td>
                            <td className="p-3 uppercase text-[11px]">{sc.scope}</td>
                            <td className="p-3 text-[11px]">{sc.destination}</td>
                            <td className="p-3 text-[11px]">Lokal: {sc.keep_local} | Cloud: {sc.keep_cloud}</td>
                            <td className="p-3 text-[11px] text-slate-500">{sc.last_run_at ? new Date(sc.last_run_at).toLocaleString('id-ID') : 'Belum pernah'}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                </div>
              </div>
            )}
          </div>
        )}

        {/* POWERDNS */}
        {active === 'dns' && (
          <div className="space-y-6">
            <div className="rounded-2xl border border-sky-200 bg-sky-50/80 px-4 py-3 text-xs text-sky-900">
              PowerDNS bersifat <strong>Opsional</strong>. Jika domain Anda sudah menggunakan DNS eksternal (seperti <strong>Cloudflare</strong>), lewati bagian ini.
            </div>
            {dnsMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{dnsMsg}</div>}
            <form onSubmit={handleCreateZone} className="glass-panel rounded-2xl p-5 space-y-3">
              <h2 className="text-sm font-bold text-slate-800">PowerDNS — Buat Zone</h2>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                <input type="text" placeholder="Domain Zone" value={dnsDomain} onChange={(e) => setDnsDomain(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs" />
                <input type="text" placeholder="Nameserver" value={dnsNs} onChange={(e) => setDnsNs(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs" />
              </div>
              <button type="submit" className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Buat Zone</button>
            </form>
            <form onSubmit={handleAddRecord} className="glass-panel rounded-2xl p-5 space-y-3">
              <h2 className="text-sm font-bold text-slate-800">Tambah DNS Record</h2>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                <input type="text" placeholder="Name (@ / www)" value={recName} onChange={(e) => setRecName(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs" />
                <select value={recType} onChange={(e) => setRecType(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs">
                  {['A', 'AAAA', 'CNAME', 'MX', 'TXT', 'NS'].map((t) => <option key={t} value={t}>{t}</option>)}
                </select>
                <input type="text" placeholder="Content (IP / Target)" value={recContent} onChange={(e) => setRecContent(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs" />
              </div>
              <button type="submit" className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Tambah Record</button>
            </form>
          </div>
        )}

        {/* FIREWALL MANAGEMENT */}
        {active === 'firewall' && (
          <div className="space-y-6">
            {/* Firewall Status Card */}
            <div className="glass-panel rounded-2xl p-5 space-y-4">
              <div className="flex items-center justify-between">
                <div className="font-bold text-sm text-slate-800 flex items-center gap-2">
                  <Shield className="w-4 h-4 text-emerald-600" /> Firewall Status
                </div>
                <span className={`px-3 py-1 rounded-full text-xs font-bold ${fwSvc?.active ? 'bg-emerald-100 text-emerald-700' : 'bg-rose-100 text-rose-700'}`}>
                  ● {fwSvc?.active ? 'ON' : 'OFF'}
                </span>
              </div>
              <div className="flex flex-wrap gap-2">
                <button onClick={() => handleServiceControl('firewalld', 'start')} className="px-4 py-2 rounded-xl bg-emerald-100 hover:bg-emerald-200 text-emerald-800 font-semibold text-xs">▶ Start</button>
                <button onClick={() => handleServiceControl('firewalld', 'stop')} className="px-4 py-2 rounded-xl bg-amber-100 hover:bg-amber-200 text-amber-800 font-semibold text-xs">❚❚ Stop</button>
                <button onClick={() => handleServiceControl('firewalld', 'restart')} className="px-4 py-2 rounded-xl bg-white border border-slate-200 text-slate-700 font-semibold text-xs">↻ Reload</button>
                <button onClick={() => setShowFwProfileModal(true)} disabled={busyKey === 'fw.defaults'} className="ml-auto inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs">
                  {busyKey === 'fw.defaults' && <Loader2 className="w-3.5 h-3.5 animate-spin" />}
                  Terapkan Default Keamanan
                </button>
              </div>
            </div>

            {fwMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{fwMsg}</div>}

            {/* Add Rule + Whitelist/Block */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <form onSubmit={handleAllowPort} className="glass-panel rounded-2xl p-5 space-y-3">
                <h2 className="text-sm font-bold text-slate-800">Firewall Rules — Port & Port Range</h2>
                <div className="grid grid-cols-3 gap-2">
                  <select value={fwBackend} onChange={(e) => setFwBackend(e.target.value)} className="glass-input rounded-xl px-2.5 py-2 text-xs">
                    <option value="firewalld">FirewallD</option>
                    <option value="csf">CSF</option>
                  </select>
                  <input type="text" placeholder="80 / 3000-3010" value={fwPort} onChange={(e) => setFwPort(e.target.value)} required className="glass-input rounded-xl px-2.5 py-2 text-xs" />
                  <select value={fwProto} onChange={(e) => setFwProto(e.target.value)} className="glass-input rounded-xl px-2.5 py-2 text-xs">
                    <option value="tcp">TCP</option>
                    <option value="udp">UDP</option>
                  </select>
                </div>
                <div className="flex gap-2">
                  <button type="submit" className="rounded-xl bg-orange-500 hover:bg-orange-400 text-white font-semibold text-xs px-4 py-2">+ Add Rule</button>
                  <button type="button" onClick={handleDenyPort} className="rounded-xl bg-rose-100 text-rose-700 font-semibold text-xs px-4 py-2">Tutup Port</button>
                </div>
              </form>

              <form onSubmit={handleBlockIP} className="glass-panel rounded-2xl p-5 space-y-3">
                <h2 className="text-sm font-bold text-slate-800">Whitelist / Blokir IP & Range (CIDR)</h2>
                <input type="text" placeholder="IP atau CIDR (mis. 192.168.1.0/24)" value={fwIP} onChange={(e) => setFwIP(e.target.value)} required className="glass-input w-full rounded-xl px-3 py-2 text-xs" />
                <div className="flex gap-2">
                  <button type="button" onClick={handleWhitelistIP} className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Whitelist IP</button>
                  <button type="submit" className="rounded-xl bg-rose-600 text-white font-semibold text-xs px-4 py-2">Blokir IP</button>
                  <button type="button" onClick={handleUnblockFwIP} className="rounded-xl bg-sky-600 text-white font-semibold text-xs px-4 py-2">Unblock IP</button>
                </div>
              </form>
            </div>

            {/* Firewall Table */}
            <div className="glass-panel rounded-2xl p-5 overflow-x-auto">
              <h2 className="text-sm font-bold text-slate-800 mb-3">Firewall Rules Table</h2>
              <table className="w-full text-left text-xs">
                <thead className="bg-emerald-50/90 text-[10px] font-bold uppercase tracking-wider text-slate-500">
                  <tr>
                    <th className="p-2.5">ID</th>
                    <th className="p-2.5">TARGET / PORT</th>
                    <th className="p-2.5">TYPE</th>
                    <th className="p-2.5">BACKEND</th>
                    <th className="p-2.5">STATUS</th>
                    <th className="p-2.5 text-right">ACTION</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {fwRules.length === 0 ? (
                    <tr><td colSpan={6} className="p-4 text-center text-slate-400">Belum ada rule tercatat.</td></tr>
                  ) : fwRules.map((r, idx) => (
                    <tr key={r.id} className="hover:bg-white/60">
                      <td className="p-2.5 font-semibold text-slate-500">#{idx + 1}</td>
                      <td className="p-2.5 font-semibold text-slate-800">{r.target}</td>
                      <td className="p-2.5"><span className="px-2 py-0.5 rounded bg-sky-100 text-sky-700 font-medium">{r.rule_type}</span></td>
                      <td className="p-2.5 text-slate-600">{r.backend}</td>
                      <td className="p-2.5"><span className={`px-2 py-0.5 rounded font-semibold ${r.action === 'allow' ? 'bg-emerald-100 text-emerald-700' : 'bg-rose-100 text-rose-700'}`}>{r.action.toUpperCase()}</span></td>
                      <td className="p-2.5 text-right">
                        <button onClick={() => handleDeleteFwRule(r.id)} className="px-2 py-1 rounded-lg bg-rose-50 text-rose-600 hover:bg-rose-100"><X className="w-3.5 h-3.5" /></button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {/* Intrusion Log, Auto-Ban (3x -> 2h) & Whitelist Manager */}
            <div className="glass-panel rounded-2xl p-5 space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h2 className="text-sm font-bold text-slate-800">Keamanan Login, Auto-Ban (3x Gagal → 2 Jam) & Whitelist IP</h2>
                  <p className="text-[11px] text-slate-500">IP yang salah login 3x berturut-turut otomatis diblokir 2 jam dan otomatis terbuka kembali (Auto-Unban tiap 1 menit).</p>
                </div>
                <div className="flex items-center gap-2">
                  {yourIP && (
                    <button
                      type="button"
                      onClick={() => handleAddWhitelist(yourIP, 'IP Admin Saat Ini')}
                      className="rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-700 hover:bg-emerald-100 text-[11px] font-semibold px-3 py-1.5"
                    >
                      + Whitelist IP Saya ({yourIP})
                    </button>
                  )}
                  <button type="button" onClick={loadIntrusionData} className="rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-700 hover:bg-slate-50">
                    <RefreshCw className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>

              <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
                {/* IP Terblokir */}
                <div className="rounded-xl border border-rose-200/70 bg-white/85 p-4 space-y-3">
                  <div className="flex items-center justify-between">
                    <h3 className="text-xs font-bold text-rose-800">IP Terblokir ({ipBans.length})</h3>
                  </div>
                  <form onSubmit={handleManualBanIP} className="flex flex-wrap gap-2">
                    <input type="text" placeholder="IP (mis. 1.2.3.4)" value={banIPInput} onChange={(e) => setBanIPInput(e.target.value)} required className="glass-input flex-1 min-w-[120px] rounded-xl px-2.5 py-1.5 text-xs" />
                    <input type="text" placeholder="Alasan (opsional)" value={banReason} onChange={(e) => setBanReason(e.target.value)} className="glass-input flex-1 min-w-[120px] rounded-xl px-2.5 py-1.5 text-xs" />
                    <label className="inline-flex items-center gap-1 text-[11px] text-slate-600">
                      <input type="checkbox" checked={banPerm} onChange={(e) => setBanPerm(e.target.checked)} /> Permanen
                    </label>
                    <button type="submit" className="rounded-xl bg-rose-600 hover:bg-rose-500 text-white font-semibold text-[11px] px-3 py-1.5">Blokir IP</button>
                  </form>
                  <div className="divide-y divide-slate-100 max-h-52 overflow-y-auto text-xs">
                    {ipBans.length === 0 ? (
                      <div className="py-4 text-center text-slate-400">Tidak ada IP yang sedang diblokir.</div>
                    ) : ipBans.map((b) => (
                      <div key={b.id} className="py-2 flex items-center justify-between gap-2">
                        <div className="min-w-0">
                          <div className="font-mono font-bold text-slate-800">{b.ip} {b.country && <span className="ml-1 px-1.5 py-0.5 rounded bg-slate-100 text-[10px] font-sans text-slate-600">{b.country}</span>}</div>
                          <div className="text-[10px] text-slate-500 truncate">{b.reason} • {b.permanent ? 'Permanen' : `Sampai ${new Date(b.banned_until).toLocaleTimeString('id-ID')}`}</div>
                        </div>
                        <div className="flex items-center gap-1 shrink-0">
                          <button type="button" onClick={() => handleUnbanIP(b.ip)} className="px-2.5 py-1 rounded-lg bg-emerald-600 text-white text-[10px] font-semibold">Lepas Blokir</button>
                          <button type="button" onClick={() => handleAddWhitelist(b.ip, 'Dipulihkan dari ban')} className="px-2 py-1 rounded-lg border border-emerald-200 bg-emerald-50 text-emerald-700 text-[10px] font-semibold">Whitelist</button>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>

                {/* IP Whitelist */}
                <div className="rounded-xl border border-emerald-200/70 bg-white/85 p-4 space-y-3">
                  <h3 className="text-xs font-bold text-emerald-800">IP Whitelist / Kebal Auto-Ban ({ipWhitelist.length})</h3>
                  <form onSubmit={(e) => { e.preventDefault(); handleAddWhitelist() }} className="flex flex-wrap gap-2">
                    <input type="text" placeholder="IP / Segmen CIDR (mis. 103.88.201.0/24)" value={wlIP} onChange={(e) => setWlIP(e.target.value)} required className="glass-input flex-1 min-w-[140px] rounded-xl px-2.5 py-1.5 text-xs" />
                    <input type="text" placeholder="Catatan (mis. ISP / Kantor)" value={wlNote} onChange={(e) => setWlNote(e.target.value)} className="glass-input flex-1 min-w-[120px] rounded-xl px-2.5 py-1.5 text-xs" />
                    <button type="submit" className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-[11px] px-3 py-1.5">Tambah Whitelist</button>
                  </form>
                  <div className="divide-y divide-slate-100 max-h-52 overflow-y-auto text-xs">
                    {ipWhitelist.length === 0 ? (
                      <div className="py-4 text-center text-slate-400">Belum ada IP di whitelist.</div>
                    ) : ipWhitelist.map((w) => (
                      <div key={w.id} className="py-2 flex items-center justify-between gap-2">
                        <div>
                          <span className="font-mono font-bold text-slate-800">{w.ip}</span>
                          {w.note && <span className="text-[11px] text-slate-500 ml-2">— {w.note}</span>}
                        </div>
                        <button type="button" onClick={() => handleRemoveWhitelist(w.ip)} className="px-2 py-1 rounded-lg bg-rose-50 text-rose-600 text-[10px]">Hapus</button>
                      </div>
                    ))}
                  </div>
                </div>
              </div>

              {/* GeoIP Country Filter & Top Attacking Countries */}
              <div className="rounded-xl border border-sky-200/80 bg-sky-50/40 p-4 space-y-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <h3 className="text-xs font-bold text-slate-800">GeoIP Country Filter (Khusus Akses Panel :8443 — Aman untuk SSL & Googlebot)</h3>
                    <p className="text-[11px] text-slate-500">
                      Status DB Lokal: {geoStatus.mmdb_ready ? <span className="text-emerald-700 font-semibold">✓ DB-IP Lite aktif ({geoStatus.size_mb} MB, offline lookup)</span> : <span className="text-amber-700">Belum diunduh (pakai CF-IPCountry / fallback cache)</span>}
                    </p>
                  </div>
                  <button type="button" onClick={handleUpdateGeoDB} disabled={!!busyKey} className="rounded-xl border border-sky-200 bg-white px-3 py-1.5 text-[11px] font-semibold text-sky-700 hover:bg-sky-50">
                    {busyKey === 'geoip.db' ? 'Mengunduh...' : 'Update DB GeoIP (Gratis)'}
                  </button>
                </div>

                {topCountries.length > 0 && (
                  <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                    <span className="font-semibold text-slate-600">Top Negara Penyerang:</span>
                    {topCountries.map((tc) => (
                      <span key={tc.country} className="px-2 py-0.5 rounded-full bg-rose-100 text-rose-700 font-semibold">
                        {tc.country}: {tc.count}x
                      </span>
                    ))}
                  </div>
                )}

                <form onSubmit={handleSaveGeoIP} className="grid grid-cols-1 md:grid-cols-4 gap-2.5 items-end">
                  <label className="inline-flex items-center gap-2 text-xs font-medium text-slate-700 py-2">
                    <input type="checkbox" checked={geoCfg.enabled} onChange={(e) => setGeoCfg({ ...geoCfg, enabled: e.target.checked })} />
                    Aktifkan Filter Negara
                  </label>
                  <div>
                    <label className="text-[10px] font-medium text-slate-500 block mb-1">Mode Filter</label>
                    <select value={geoCfg.mode} onChange={(e) => setGeoCfg({ ...geoCfg, mode: e.target.value })} className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs">
                      <option value="whitelist">Whitelist (Hanya izinkan negara ini)</option>
                      <option value="blacklist">Blacklist (Blokir negara ini)</option>
                    </select>
                  </div>
                  <div>
                    <label className="text-[10px] font-medium text-slate-500 block mb-1">Kode Negara ISO (pisah koma)</label>
                    <input type="text" placeholder="ID,SG,MY" value={geoCountriesInput} onChange={(e) => setGeoCountriesInput(e.target.value)} className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs font-mono uppercase" />
                  </div>
                  <button type="submit" disabled={!!busyKey} className="rounded-xl bg-sky-600 hover:bg-sky-500 text-white font-semibold text-xs px-4 py-2">
                    Simpan Filter Negara
                  </button>
                </form>
              </div>

              {/* Ringkasan Pola Serangan per IP (Tabel Terstruktur) */}
              <div className="overflow-x-auto rounded-xl border border-slate-200/80 bg-white/85">
                <div className="px-3.5 py-2.5 bg-slate-50 border-b border-slate-200/70 text-xs font-bold text-slate-700">
                  Ringkasan Pola Serangan per IP ({attackSummary.length})
                </div>
                <table className="w-full text-left text-xs">
                  <thead className="bg-slate-50/70 text-[10px] font-bold uppercase tracking-wider text-slate-500">
                    <tr>
                      <th className="p-2.5">IP Address</th>
                      <th className="p-2.5">Negara</th>
                      <th className="p-2.5">Jumlah Serangan</th>
                      <th className="p-2.5">Metode</th>
                      <th className="p-2.5">Target</th>
                      <th className="p-2.5">Status</th>
                      <th className="p-2.5 text-right">Aksi</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {attackSummary.length === 0 ? (
                      <tr><td colSpan={7} className="p-4 text-center text-slate-400">Belum ada pola serangan tercatat.</td></tr>
                    ) : attackSummary.map((r) => (
                      <tr key={r.ip} className="hover:bg-slate-50/60">
                        <td className="p-2.5 font-mono font-bold text-slate-800">{r.ip}</td>
                        <td className="p-2.5"><span className="px-2 py-0.5 rounded bg-slate-100 text-[10px] font-bold text-slate-700">{r.country || '-'}</span></td>
                        <td className="p-2.5 font-bold text-rose-700">{r.count}x</td>
                        <td className="p-2.5 text-slate-700">{r.method}</td>
                        <td className="p-2.5 font-mono text-[11px] text-slate-500">{r.target || '-'}</td>
                        <td className="p-2.5">
                          <span className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${
                            r.status.includes('Blokir') || r.status.includes('Ban') ? 'bg-rose-100 text-rose-700'
                              : r.status === 'Whitelist' ? 'bg-emerald-100 text-emerald-700'
                                : 'bg-amber-100 text-amber-800'
                          }`}>{r.status}</span>
                        </td>
                        <td className="p-2.5 text-right space-x-1 whitespace-nowrap">
                          {!r.status.includes('Blokir') && !r.status.includes('Ban') && r.status !== 'Whitelist' && (
                            <>
                              <button type="button" onClick={() => handleQuickBanIP(r.ip, r.method, false)} className="px-2 py-1 rounded-lg bg-amber-100 text-amber-800 hover:bg-amber-200 text-[10px] font-semibold">Blokir 2j</button>
                              <button type="button" onClick={() => handleQuickBanIP(r.ip, r.method, true)} className="px-2 py-1 rounded-lg bg-rose-600 text-white hover:bg-rose-500 text-[10px] font-semibold">Permanen</button>
                            </>
                          )}
                          {(r.status.includes('Blokir') || r.status.includes('Ban')) && (
                            <button type="button" onClick={() => handleUnbanIP(r.ip)} className="px-2 py-1 rounded-lg bg-emerald-600 text-white text-[10px] font-semibold">Unban</button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {/* Log Aktivitas Mencurigakan */}
              <div className="overflow-x-auto rounded-xl border border-slate-200/80 bg-white/85">
                <div className="px-3.5 py-2.5 bg-slate-50 border-b border-slate-200/70 text-xs font-bold text-slate-700">
                  Log Aktivitas Mencurigakan & Keamanan Login
                </div>
                <table className="w-full text-left text-xs">
                  <thead className="bg-slate-50/70 text-[10px] font-bold uppercase tracking-wider text-slate-500">
                    <tr>
                      <th className="p-2.5">Waktu</th>
                      <th className="p-2.5">IP Address</th>
                      <th className="p-2.5">Negara</th>
                      <th className="p-2.5">Aksi</th>
                      <th className="p-2.5">Keterangan / Target</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {secLogs.length === 0 ? (
                      <tr><td colSpan={5} className="p-4 text-center text-slate-400">Belum ada catatan aktivitas keamanan.</td></tr>
                    ) : secLogs.map((l) => (
                      <tr key={l.id} className="hover:bg-slate-50/60">
                        <td className="p-2.5 text-[11px] text-slate-500">{new Date(l.created_at).toLocaleString('id-ID')}</td>
                        <td className="p-2.5 font-mono font-semibold text-slate-800">{l.ip_address || '-'}</td>
                        <td className="p-2.5"><span className="px-2 py-0.5 rounded bg-slate-100 text-[10px] font-bold text-slate-700">{l.country || '-'}</span></td>
                        <td className="p-2.5">
                          <span className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${
                            l.action.includes('banned') || l.action.includes('ban') || l.action.includes('geo_blocked') ? 'bg-rose-100 text-rose-700'
                              : l.action.includes('failed') ? 'bg-amber-100 text-amber-800'
                                : 'bg-emerald-100 text-emerald-700'
                          }`}>
                            {l.action}
                          </span>
                        </td>
                        <td className="p-2.5 text-slate-600">{l.target || '-'}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {/* AI Security Advisor (OpenRouter Free/Paid & Cloudflare Workers AI) */}
              <div className="rounded-xl border border-violet-200/80 bg-violet-50/40 p-4 space-y-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <h3 className="text-xs font-bold text-slate-800">AI Security Advisor (Analisa Pola Serangan On-Demand)</h3>
                    <p className="text-[11px] text-slate-500">Pilih model Gratis (`:free` / Cloudflare Workers AI) atau model Berbayar OpenRouter sesuai preferensi Anda.</p>
                  </div>
                  <button type="button" onClick={handleRunAIAnalyze} disabled={!!busyKey} className="inline-flex items-center gap-1.5 rounded-xl bg-violet-600 hover:bg-violet-500 disabled:opacity-50 text-white font-semibold text-xs px-4 py-2">
                    {busyKey === 'ai.analyze' ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Activity className="w-3.5 h-3.5" />}
                    {busyKey === 'ai.analyze' ? 'Menganalisa...' : 'Analisa Pola Serangan (AI)'}
                  </button>
                </div>

                <form onSubmit={handleSaveAIConfig} className="grid grid-cols-1 md:grid-cols-4 gap-2.5 items-end">
                  <div>
                    <label className="text-[10px] font-medium text-slate-500 block mb-1">Provider AI</label>
                    <select
                      value={aiCfg.provider}
                      onChange={(e) => {
                        const prov = e.target.value
                        setAiCfg({
                          ...aiCfg,
                          provider: prov,
                          model: prov === 'cloudflare' ? '@cf/meta/llama-3.1-8b-instruct' : 'meta-llama/llama-3.3-70b-instruct:free',
                        })
                      }}
                      className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs"
                    >
                      <option value="openrouter">OpenRouter (Free & Berbayar)</option>
                      <option value="cloudflare">Cloudflare Workers AI (Free Tier)</option>
                    </select>
                  </div>
                  <div>
                    <label className="text-[10px] font-medium text-slate-500 block mb-1">Model Preset / Custom ID</label>
                    <input
                      type="text"
                      list="nusa-ai-models"
                      value={aiCfg.model}
                      onChange={(e) => setAiCfg({ ...aiCfg, model: e.target.value })}
                      placeholder="Pilih atau ketik model ID..."
                      className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs font-mono"
                    />
                    <datalist id="nusa-ai-models">
                      <option value="meta-llama/llama-3.3-70b-instruct:free">OpenRouter Free — Llama 3.3 70B</option>
                      <option value="google/gemma-2-9b-it:free">OpenRouter Free — Gemma 2 9B</option>
                      <option value="qwen/qwen-2.5-72b-instruct:free">OpenRouter Free — Qwen 2.5 72B</option>
                      <option value="openai/gpt-4o-mini">OpenRouter Berbayar — GPT-4o Mini</option>
                      <option value="anthropic/claude-3.5-sonnet">OpenRouter Berbayar — Claude 3.5 Sonnet</option>
                      <option value="google/gemini-2.5-flash">OpenRouter Berbayar — Gemini 2.5 Flash</option>
                      <option value="@cf/meta/llama-3.1-8b-instruct">Cloudflare AI — Llama 3.1 8B</option>
                    </datalist>
                  </div>
                  {aiCfg.provider === 'cloudflare' && (
                    <div>
                      <label className="text-[10px] font-medium text-slate-500 block mb-1">Cloudflare Account ID</label>
                      <input type="text" value={aiCfg.account_id} onChange={(e) => setAiCfg({ ...aiCfg, account_id: e.target.value })} placeholder="Account ID" className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs font-mono" />
                    </div>
                  )}
                  <div>
                    <label className="text-[10px] font-medium text-slate-500 block mb-1">API Key {aiCfg.has_api_key ? '(Tersimpan — kosongkan jika tetap)' : ''}</label>
                    <input type="password" value={aiApiKeyInput} onChange={(e) => setAiApiKeyInput(e.target.value)} placeholder="sk-or-... / CF Token" className="glass-input w-full rounded-xl px-2.5 py-1.5 text-xs" />
                  </div>
                  <button type="submit" disabled={!!busyKey} className="rounded-xl bg-slate-800 hover:bg-slate-700 text-white font-semibold text-xs px-4 py-2">
                    Simpan Config AI
                  </button>
                </form>

                {aiError && (
                  <div className="rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs text-rose-800">
                    ❌ {aiError}
                  </div>
                )}

                {aiStructured ? (
                  <div className="space-y-3 rounded-xl border border-violet-200 bg-white/95 p-4 text-xs">
                    {aiStructured.summary && (
                      <div className="text-slate-700 leading-relaxed font-medium bg-violet-50/60 border border-violet-100 rounded-lg px-3 py-2">
                        {aiStructured.summary}
                      </div>
                    )}
                    {Array.isArray(aiStructured.rows) && aiStructured.rows.length > 0 && (
                      <div className="overflow-x-auto rounded-lg border border-slate-200/80">
                        <table className="w-full text-left text-xs">
                          <thead className="bg-violet-50/80 text-[10px] font-bold uppercase tracking-wider text-slate-600">
                            <tr>
                              <th className="p-2.5">IP Address</th>
                              <th className="p-2.5">Negara</th>
                              <th className="p-2.5">Jumlah</th>
                              <th className="p-2.5">Metode</th>
                              <th className="p-2.5">Risiko</th>
                              <th className="p-2.5">Rekomendasi Aksi</th>
                              <th className="p-2.5 text-right">Tindakan Cepat</th>
                            </tr>
                          </thead>
                          <tbody className="divide-y divide-slate-100">
                            {aiStructured.rows.map((row, idx) => (
                              <tr key={idx} className="hover:bg-violet-50/30">
                                <td className="p-2.5 font-mono font-bold text-slate-800">{row.ip || '-'}</td>
                                <td className="p-2.5"><span className="px-2 py-0.5 rounded bg-slate-100 text-[10px] font-bold text-slate-700">{row.country || '-'}</span></td>
                                <td className="p-2.5 font-bold text-rose-700">{row.count ?? '-'}x</td>
                                <td className="p-2.5 text-slate-700">{row.method || '-'}</td>
                                <td className="p-2.5">
                                  <span className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${
                                    String(row.risk).toLowerCase().includes('tinggi') ? 'bg-rose-100 text-rose-700'
                                      : String(row.risk).toLowerCase().includes('sedang') ? 'bg-amber-100 text-amber-800'
                                        : 'bg-emerald-100 text-emerald-700'
                                  }`}>{row.risk || '-'}</span>
                                </td>
                                <td className="p-2.5 text-slate-600">{row.action || '-'}</td>
                                <td className="p-2.5 text-right space-x-1 whitespace-nowrap">
                                  {row.ip && row.ip !== '-' && (
                                    <>
                                      <button type="button" onClick={() => handleQuickBanIP(row.ip, `AI: ${row.method || 'Berisiko'}`, false)} className="px-2 py-1 rounded-lg bg-amber-100 text-amber-800 hover:bg-amber-200 text-[10px] font-semibold">+ Blokir 2j</button>
                                      <button type="button" onClick={() => handleQuickBanIP(row.ip, `AI: ${row.method || 'Berisiko'}`, true)} className="px-2 py-1 rounded-lg bg-rose-600 text-white hover:bg-rose-500 text-[10px] font-semibold">Permanen</button>
                                    </>
                                  )}
                                </td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                    )}
                    {Array.isArray(aiStructured.recommendations) && aiStructured.recommendations.length > 0 && (
                      <div className="space-y-1">
                        <div className="font-bold text-slate-700">Langkah Mitigasi Disarankan:</div>
                        <ul className="list-disc list-inside space-y-0.5 text-slate-600">
                          {aiStructured.recommendations.map((rec, i) => <li key={i}>{rec}</li>)}
                        </ul>
                      </div>
                    )}
                  </div>
                ) : aiAnalysis && (
                  <div className="rounded-xl border border-violet-200 bg-white/95 p-4 text-xs text-slate-700 space-y-3">
                    <div className="whitespace-pre-wrap leading-relaxed">{aiAnalysis}</div>
                    {(() => {
                      const ips = Array.from(new Set(aiAnalysis.match(/\b(?:\d{1,3}\.){3}\d{1,3}(?:\/\d{1,2})?\b/g) || []))
                      if (ips.length === 0) return null
                      return (
                        <div className="pt-2 border-t border-slate-100 flex flex-wrap items-center gap-1.5">
                          <span className="font-bold text-slate-700">Blokir Cepat IP dari Analisa:</span>
                          {ips.slice(0, 10).map((ipItem) => (
                            <button
                              key={ipItem}
                              type="button"
                              onClick={() => handleQuickBanIP(ipItem, 'Diblokir dari Analisa AI', true)}
                              className="px-2.5 py-1 rounded-lg bg-rose-50 border border-rose-200 text-rose-700 hover:bg-rose-100 font-mono text-[11px] font-semibold"
                            >
                              + Blokir {ipItem}
                            </button>
                          ))}
                        </div>
                      )
                    })()}
                  </div>
                )}
              </div>
            </div>
          </div>
        )}

        {/* SMTP */}
        {active === 'email' && (
          <div className="space-y-6">
            {smtpMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{smtpMsg}</div>}
            <form onSubmit={handleSaveSmtp} className="glass-panel rounded-2xl p-5 space-y-3">
              <h2 className="text-sm font-bold text-slate-800">Konfigurasi Notifikasi SMTP (Ringan, Tanpa Webmail)</h2>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                <input type="text" placeholder="SMTP Host" value={smtpHost} onChange={(e) => setSmtpHost(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs" />
                <input type="number" placeholder="Port (587)" value={smtpPort} onChange={(e) => setSmtpPort(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs" />
                <input type="text" placeholder="Username" value={smtpUser} onChange={(e) => setSmtpUser(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs" />
                <input type="password" placeholder="Password" value={smtpPass} onChange={(e) => setSmtpPass(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs" />
                <input type="email" placeholder="From Email" value={smtpFrom} onChange={(e) => setSmtpFrom(e.target.value)} required className="glass-input md:col-span-2 rounded-xl px-3 py-2 text-xs" />
              </div>
              <button type="submit" className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Simpan SMTP</button>
            </form>
            <form onSubmit={handleTestSmtp} className="glass-panel rounded-2xl p-5 flex gap-3">
              <input type="email" placeholder="Email tujuan test" value={smtpTestTo} onChange={(e) => setSmtpTestTo(e.target.value)} required className="glass-input flex-1 rounded-xl px-3 py-2 text-xs" />
              <button type="submit" className="rounded-xl bg-sky-600 text-white font-semibold text-xs px-4 py-2">Kirim Test</button>
            </form>
            <form onSubmit={handleSaveLoginSecurity} className="glass-panel rounded-2xl p-5 space-y-3">
              <div>
                <h2 className="text-sm font-bold text-slate-800">Keamanan Login & CAPTCHA</h2>
                <p className="text-[11px] text-slate-500">Aktifkan verifikasi anti-bot pada halaman login setelah panel siap digunakan.</p>
              </div>
              {secMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{secMsg}</div>}
              <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
                <select value={secCaptchaMode} onChange={(e) => setSecCaptchaMode(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-slate-800">
                  <option value="off">CAPTCHA: Nonaktif (Default)</option>
                  <option value="builtin">CAPTCHA: Offline Built-in (Tanpa API Key)</option>
                  <option value="turnstile">CAPTCHA: Cloudflare Turnstile</option>
                  <option value="recaptcha">CAPTCHA: Google reCAPTCHA v2</option>
                </select>
                <input type="text" placeholder="Site Key (khusus Turnstile/reCAPTCHA)" value={secSiteKey} onChange={(e) => setSecSiteKey(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-slate-800" />
                <input type="password" placeholder={secHasSecret ? 'Secret Key (tersimpan, isi untuk ganti)' : 'Secret Key (khusus Turnstile/reCAPTCHA)'} value={secSecretKey} onChange={(e) => setSecSecretKey(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-slate-800" />
              </div>
              <button type="submit" disabled={!!busyKey} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-4 py-2">
                {busyKey === 'sec.login' ? 'Menyimpan...' : 'Simpan Keamanan Login'}
              </button>
            </form>
          </div>
        )}

        {/* USERS & ACL */}
        {active === 'users' && (
          <div className="space-y-6">
            <form onSubmit={handleCreateUser} className="glass-panel rounded-2xl p-5 space-y-3">
              <h2 className="text-sm font-bold text-slate-800 flex items-center gap-2"><UserPlus className="w-4 h-4 text-emerald-600" /> Create User & ACL Role</h2>
              {userMsg && <div className="text-xs px-3 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800">{userMsg}</div>}
              <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
                <input type="text" placeholder="Username" value={newUserName} onChange={(e) => setNewUserName(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs" />
                <input type="email" placeholder="Email" value={newUserEmail} onChange={(e) => setNewUserEmail(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs" />
                <input type="password" placeholder="Password (min 8)" value={newUserPass} onChange={(e) => setNewUserPass(e.target.value)} required className="glass-input rounded-xl px-3 py-2 text-xs" />
                <select value={newUserRole} onChange={(e) => setNewUserRole(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs">
                  <option value="user">Role: User</option>
                  <option value="reseller">Role: Reseller</option>
                  <option value="superadmin">Role: SuperAdmin</option>
                </select>
              </div>
              <button type="submit" className="rounded-xl bg-emerald-600 text-white font-semibold text-xs px-4 py-2">Tambah User</button>
            </form>

            <div className="glass-panel rounded-2xl p-5">
              <h2 className="text-sm font-bold text-slate-800 mb-3">List Users ({usersList.length})</h2>
              <div className="space-y-2">
                {usersList.map((u) => (
                  <div key={u.id} className="flex items-center justify-between rounded-xl bg-white/80 border border-slate-200/80 px-4 py-2.5 text-xs">
                    <div><span className="font-semibold text-slate-800">{u.username}</span><span className="text-slate-500 ml-2">{u.email}</span></div>
                    <span className="px-2.5 py-0.5 rounded-full bg-emerald-100 text-emerald-700 font-semibold">{u.role}</span>
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}
      </main>

      {/* Modal Ganti Password Database */}
      {dbPassModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/35 backdrop-blur-sm p-4">
          <form onSubmit={handleResetDbPassword} className="glass-panel w-full max-w-sm rounded-3xl p-6 space-y-4">
            <div className="flex items-start justify-between">
              <div>
                <h2 className="text-base font-bold text-slate-900">Ganti Password Database</h2>
                <p className="text-xs text-slate-500 mt-0.5">User: <span className="font-mono font-semibold">{dbPassModal.db_user}</span> (DB: {dbPassModal.db_name})</p>
              </div>
              <button type="button" onClick={() => setDbPassModal(null)} className="text-xs px-3 py-1 rounded-xl border border-slate-200 bg-white text-slate-600">Tutup</button>
            </div>
            <div className="flex items-center gap-1.5">
              <input type="text" value={dbNewPassInput} onChange={(e) => setDbNewPassInput(e.target.value)} required minLength={6} placeholder="Password baru..." className="glass-input flex-1 rounded-xl px-3 py-2 text-xs font-mono text-slate-800" />
              <button type="button" onClick={() => setDbNewPassInput(genStrongDbPass())} className="p-2 rounded-xl border border-slate-200 bg-white text-emerald-600 hover:bg-emerald-50" title="Generate password">
                <RefreshCw className="w-3.5 h-3.5" />
              </button>
              <button type="button" onClick={() => { navigator.clipboard?.writeText(dbNewPassInput); pushToast('success', 'Password disalin') }} className="p-2 rounded-xl border border-slate-200 bg-white text-slate-600 hover:bg-slate-50" title="Copy">
                <Copy className="w-3.5 h-3.5" />
              </button>
            </div>
            <div className="flex justify-end gap-2">
              <button type="button" onClick={() => setDbPassModal(null)} className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs text-slate-600">Batal</button>
              <button type="submit" disabled={!!busyKey} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-5 py-2">Simpan Password DB</button>
            </div>
          </form>
        </div>
      )}

      {/* Move / Copy Modal */}
      {moveCopyModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/35 backdrop-blur-sm p-4">
          <form onSubmit={handleConfirmMoveCopy} className="glass-panel w-full max-w-md rounded-3xl p-6 space-y-4 shadow-xl">
            <div className="flex items-center justify-between border-b border-slate-200 pb-3">
              <div className="flex items-center gap-2 text-sm font-bold text-slate-800">
                {moveCopyModal.mode === 'move' ? <Move className="w-4 h-4 text-emerald-600" /> : <Copy className="w-4 h-4 text-emerald-600" />}
                {moveCopyModal.mode === 'move' ? 'Pindahkan File / Folder (Move)' : 'Salin File / Folder (Copy)'}
              </div>
              <button type="button" onClick={() => setMoveCopyModal(null)} className="text-slate-400 hover:text-slate-700"><X className="w-4 h-4" /></button>
            </div>
            <div className="text-xs text-slate-600">
              Item terpilih (<span className="font-semibold text-slate-800">{moveCopyModal.items.length}</span>):{' '}
              <span className="font-mono text-[11px] text-slate-700">{moveCopyModal.items.slice(0, 3).join(', ')}{moveCopyModal.items.length > 3 ? ` +${moveCopyModal.items.length - 3} lainnya` : ''}</span>
            </div>
            <div className="space-y-1.5">
              <label className="text-xs font-semibold text-slate-700">Folder Tujuan (relatif terhadap /home/{user?.username}/web/)</label>
              <input
                type="text"
                placeholder="Contoh: niagapulse.xyz/public_html"
                value={moveCopyModal.dest}
                onChange={(e) => setMoveCopyModal((prev) => ({ ...prev, dest: e.target.value }))}
                className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800 font-mono"
              />
              <p className="text-[11px] text-slate-400">Kosongkan untuk memindahkan/menyalin ke root <code>/home/{user?.username}/web/</code>.</p>
            </div>
            <div className="flex justify-end gap-2 pt-1">
              <button type="button" onClick={() => setMoveCopyModal(null)} className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs text-slate-600">Batal</button>
              <button type="submit" disabled={!!busyKey} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white font-semibold text-xs px-4 py-2">
                {busyKey ? 'Memproses...' : (moveCopyModal.mode === 'move' ? 'Pindahkan Sekarang' : 'Salin Sekarang')}
              </button>
            </div>
          </form>
        </div>
      )}

      {/* Extract Archive Progress Modal */}
      {extractModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/35 backdrop-blur-sm p-4">
          <div className="glass-panel w-full max-w-md rounded-3xl p-6 space-y-4 animate-toast">
            <div className="flex items-center justify-between border-b border-slate-200/80 pb-3">
              <div className="flex items-center gap-2">
                <Archive className="w-4 h-4 text-emerald-600" />
                <h3 className="text-sm font-bold text-slate-800">Extract Arsip (.zip / .tar.gz)</h3>
              </div>
              {extractModal.status !== 'extracting' && (
                <button onClick={() => setExtractModal(null)} className="text-slate-400 hover:text-slate-700"><X className="w-4 h-4" /></button>
              )}
            </div>
            <div className="text-xs font-mono text-slate-700 bg-white/80 border border-slate-200 rounded-xl px-3 py-2 truncate">
              {extractModal.name}
            </div>
            <div className="space-y-2">
              <div className="h-2.5 w-full rounded-full bg-slate-100 overflow-hidden">
                <div
                  className={`h-full rounded-full transition-all duration-300 ${
                    extractModal.status === 'error'
                      ? 'bg-rose-500 w-full'
                      : extractModal.status === 'done'
                        ? 'bg-emerald-500 w-full'
                        : 'bg-gradient-to-r from-emerald-500 via-teal-500 to-sky-500 animate-pulse w-3/4'
                  }`}
                />
              </div>
              <div className={`flex items-center gap-2 text-xs font-medium ${
                extractModal.status === 'error' ? 'text-rose-700' : extractModal.status === 'done' ? 'text-emerald-700' : 'text-sky-700'
              }`}>
                {extractModal.status === 'extracting' && <Loader2 className="w-4 h-4 animate-spin shrink-0" />}
                <span>{extractModal.message}</span>
              </div>
            </div>
            {extractModal.status !== 'extracting' && (
              <div className="flex justify-end">
                <button onClick={() => setExtractModal(null)} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-4 py-2">
                  Tutup
                </button>
              </div>
            )}
          </div>
        </div>
      )}

      {/* Drag & Drop Multi-File Upload Modal */}
      {showUploadModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/30 backdrop-blur-sm p-4">
          <div className="glass-panel w-full max-w-xl rounded-3xl p-6 space-y-4">
            <div className="flex items-center justify-between border-b border-slate-200 pb-3">
              <h3 className="text-sm font-bold text-slate-800">Upload File — /home/{user.username}/web/{filePath}</h3>
              <button onClick={() => setShowUploadModal(false)} className="text-slate-400 hover:text-slate-700"><X className="w-4 h-4" /></button>
            </div>
            <label
              onDragOver={(e) => e.preventDefault()}
              onDrop={(e) => { e.preventDefault(); handleQueueFiles(e.dataTransfer.files) }}
              className="flex flex-col items-center justify-center rounded-2xl border-2 border-dashed border-emerald-300 bg-emerald-50/60 py-10 cursor-pointer hover:bg-emerald-50 transition"
            >
              <div className="text-base font-bold text-slate-800">Drop Files Here</div>
              <div className="text-xs text-slate-500 mt-1">atau klik untuk memilih banyak file sekaligus</div>
              <input type="file" multiple onChange={(e) => { handleQueueFiles(e.target.files); e.target.value = '' }} className="hidden" />
            </label>
            {uploadQueue.length > 0 && (
              <div className="space-y-2 max-h-52 overflow-y-auto text-xs">
                {uploadQueue.map((q, i) => (
                  <div key={i} className="rounded-xl bg-white/85 border border-slate-200 px-3.5 py-2.5 space-y-1.5">
                    <div className="flex items-center justify-between gap-2">
                      <span className="truncate font-medium text-slate-800">{q.file.name} ({Math.round(q.file.size / 1024)} KB)</span>
                      <span className={`font-semibold shrink-0 ${
                        q.status === 'done' ? 'text-emerald-700'
                          : q.status === 'error' ? 'text-rose-600'
                            : q.status === 'uploading' ? 'text-sky-700'
                              : 'text-slate-500'
                      }`}>
                        {q.status === 'done' ? '✓ Selesai 100%'
                          : q.status === 'error' ? '✕ Gagal'
                            : q.status === 'uploading' ? `Mengupload ${q.progress || 0}%`
                              : 'Menunggu'}
                      </span>
                    </div>
                    <div className="h-2 w-full rounded-full bg-slate-100 overflow-hidden">
                      <div
                        className={`h-full rounded-full transition-all duration-150 ${
                          q.status === 'error' ? 'bg-rose-500'
                            : q.status === 'done' ? 'bg-emerald-500'
                              : 'bg-gradient-to-r from-emerald-500 to-sky-500 animate-pulse'
                        }`}
                        style={{ width: `${q.status === 'done' ? 100 : (q.progress || 0)}%` }}
                      />
                    </div>
                    {q.error && <div className="text-[11px] text-rose-600">{q.error}</div>}
                  </div>
                ))}
              </div>
            )}
            {uploadNotice && (
              <div className={`text-xs px-3.5 py-2.5 rounded-xl border font-medium ${uploadNotice.startsWith('❌') ? 'bg-rose-50 border-rose-200 text-rose-700' : 'bg-emerald-50 border-emerald-200 text-emerald-800'}`}>
                {uploadNotice}
              </div>
            )}
            <div className="flex justify-end gap-2">
              <button type="button" onClick={() => { setUploadQueue([]); setUploadNotice('') }} disabled={isUploading} className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs text-slate-600 disabled:opacity-50">Remove all</button>
              <button type="button" onClick={handleUploadAllQueue} disabled={isUploading || uploadQueue.length === 0} className="inline-flex items-center gap-1.5 rounded-xl bg-orange-500 hover:bg-orange-400 disabled:opacity-50 text-white font-semibold text-xs px-4 py-2">
                {isUploading && <Loader2 className="w-3.5 h-3.5 animate-spin" />}
                {isUploading ? 'Mengupload...' : 'Upload all'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* File Editor Modal */}
      {editingFile && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/30 backdrop-blur-sm p-4">
          <div className="glass-panel w-full max-w-2xl rounded-3xl p-5 space-y-3">
            <div className="flex items-center justify-between">
              <h3 className="text-sm font-bold text-slate-800">Edit File: {editingFile.path}</h3>
              <button onClick={() => setEditingFile(null)} className="text-slate-400 hover:text-slate-700"><X className="w-4 h-4" /></button>
            </div>
            <textarea rows={14} value={editingFile.content} onChange={(e) => setEditingFile({ ...editingFile, content: e.target.value })} className="glass-input w-full rounded-xl p-3 font-mono text-xs text-slate-800" />
            <div className="flex justify-end gap-2">
              <button onClick={() => setEditingFile(null)} className="rounded-xl border border-slate-200 bg-white px-4 py-1.5 text-xs text-slate-600">Batal</button>
              <button onClick={handleSaveEditingFile} className="rounded-xl bg-emerald-600 text-white font-semibold px-4 py-1.5 text-xs">Simpan</button>
            </div>
          </div>
        </div>
      )}

      {/* Firewall Security Profile Modal (Standard vs Powerful) */}
      {showFwProfileModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/30 backdrop-blur-sm p-4">
          <div className="glass-panel w-full max-w-3xl max-h-[90vh] overflow-y-auto rounded-3xl p-6 space-y-5">
            <div className="flex items-start justify-between">
              <div>
                <h3 className="text-base font-bold text-slate-900">Pilih Profil Keamanan Firewall</h3>
                <p className="text-xs text-slate-500 mt-0.5">Bandingkan daftar port & keuntungan sebelum menerapkan ke Linux Firewall.</p>
              </div>
              <button onClick={() => setShowFwProfileModal(false)} className="text-slate-400 hover:text-slate-700"><X className="w-4 h-4" /></button>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              {/* STANDARD */}
              <div className="rounded-2xl bg-white/85 border border-slate-200 p-4 flex flex-col justify-between space-y-4">
                <div className="space-y-2.5">
                  <div className="flex items-center justify-between">
                    <span className="font-bold text-sm text-slate-900">Standard (Hosting Umum)</span>
                    <span className="px-2 py-0.5 rounded-full bg-sky-100 text-sky-700 font-semibold">Balanced</span>
                  </div>
                  <div className="text-slate-600">
                    <strong>ALLOW:</strong> <code>22</code> (SSH), <code>80</code> (HTTP), <code>443</code> (HTTPS), <code>8443</code> (Panel), <code>21</code> (FTP)
                  </div>
                  <div className="text-slate-600">
                    <strong>DENY:</strong> <code>3306</code> (MariaDB), <code>5432</code> (PostgreSQL), <code>6379</code> (Redis)
                  </div>
                  <div className="rounded-xl bg-sky-50 border border-sky-100 p-2.5 text-[11px] text-sky-900">
                    <strong>Keuntungan:</strong> Praktis untuk multi-user hosting & developer; mendukung FTP client langsung dan akses panel dari mana saja.
                  </div>
                </div>
                <button onClick={() => handleApplyFirewallDefaults('standard')} className="w-full rounded-xl bg-sky-600 hover:bg-sky-500 text-white font-semibold py-2">
                  Pilih Standard
                </button>
              </div>

              {/* POWERFUL */}
              <div className="rounded-2xl bg-emerald-50/80 border border-emerald-200 p-4 flex flex-col justify-between space-y-4">
                <div className="space-y-2.5">
                  <div className="flex items-center justify-between">
                    <span className="font-bold text-sm text-slate-900">Powerful (Strict Hardened)</span>
                    <span className="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-700 font-semibold">Zero-Trust</span>
                  </div>
                  <div className="text-slate-700">
                    <strong>ALLOW:</strong> <code>80</code> (Redirect/ACME), <code>443</code> (HTTPS), <code>22</code> (SSH), <code>8443</code> (Panel)
                  </div>
                  <div className="text-slate-700">
                    <strong>DENY:</strong> <code>21</code> (FTP cleartext), <code>53</code> (DNS), <code>3306</code>, <code>5432</code>, <code>6379</code>, <code>27017</code> (MongoDB), <code>11211</code> (Memcached)
                  </div>
                  <input
                    type="text"
                    placeholder="Opsional: Whitelist IP Admin (mis. 103.xx.xx.xx)"
                    value={fwAdminIP}
                    onChange={(e) => setFwAdminIP(e.target.value)}
                    className="glass-input w-full rounded-xl px-3 py-1.5 text-[11px]"
                  />
                  <div className="rounded-xl bg-emerald-100/70 border border-emerald-200 p-2.5 text-[11px] text-emerald-950">
                    <strong>Keuntungan:</strong> Menutup celah FTP cleartext, mencegah DNS amplification DDoS, dan mengunci seluruh database/cache dari bot pemindai. Ideal untuk produksi/SaaS di belakang Cloudflare.
                  </div>
                </div>
                <button onClick={() => handleApplyFirewallDefaults('powerful')} className="w-full rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold py-2">
                  Pilih Powerful (Hardened)
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Switch Web Engine Confirmation Modal */}
      {switchConfirm && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/30 backdrop-blur-sm p-4">
          <div className="glass-panel w-full max-w-md rounded-3xl p-6 space-y-4">
            <h3 className="text-base font-bold text-slate-900">Konfirmasi Switch Web Engine</h3>
            <p className="text-xs text-slate-600 leading-relaxed">
              <strong>{switchConfirm.fromLabel}</strong> saat ini sedang berjalan di port <code>80/443</code>. Karena Nginx dan Apache tidak dapat memakai port yang sama secara bersamaan, sistem perlu menghentikan <strong>{switchConfirm.fromLabel}</strong> terlebih dahulu untuk menyalakan <strong>{switchConfirm.toLabel}</strong>.
            </p>
            <div className="flex justify-end gap-2 pt-2">
              <button onClick={() => setSwitchConfirm(null)} className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs text-slate-600">
                Batal
              </button>
              <button onClick={handleConfirmSwitchEngine} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold px-4 py-2 text-xs">
                Switch ke {switchConfirm.toLabel}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Setup Server Otomatis Modal */}
      {showWizard && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/30 backdrop-blur-sm p-4">
          <div className="glass-panel w-full max-w-2xl max-h-[90vh] overflow-y-auto rounded-3xl p-6 space-y-5">
            <div className="flex items-start justify-between">
              <div>
                <h2 className="text-base font-bold text-slate-900">✨ Setup Server Otomatis (1-Klik)</h2>
                <p className="text-xs text-slate-500 mt-0.5">Pilih paket default atau tambah ekstra service sesuai kebutuhan server Anda.</p>
              </div>
              <button onClick={() => setShowWizard(false)} className="text-xs px-3 py-1 rounded-xl border border-slate-200 bg-white text-slate-600">
                {wizardRunning ? 'Sembunyikan Proses' : 'Tutup'}
              </button>
            </div>
            <div className="space-y-3 text-xs">
              <div>
                <div className="font-bold text-emerald-700 mb-2">Paket Default Direkomendasikan</div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
                  {[
                    { id: 'nginx', label: 'Nginx Web Server' },
                    { id: 'php8.3', label: 'PHP 8.3 (FPM Pool)' },
                    { id: 'mariadb', label: 'MariaDB Database' },
                    { id: 'adminer', label: 'Adminer (Import/Export SQL)' },
                    { id: 'firewalld', label: 'FirewallD' },
                  ].map((item) => (
                    <label key={item.id} className="flex items-center justify-between gap-2 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 cursor-pointer">
                      <span className="flex items-center gap-2">
                        <input type="checkbox" checked={wizardSelected.includes(item.id)} onChange={() => toggleWizardPkg(item.id)} disabled={wizardRunning} />
                        <span>{item.label}</span>
                      </span>
                      {isWizardPkgInstalled(item.id) && <span className="text-[10px] font-semibold px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-700">✓ Terpasang</span>}
                    </label>
                  ))}
                </div>
              </div>
              <div>
                <div className="font-bold text-sky-700 mb-2">Ekstra Service (Opsional)</div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
                  {[
                    { id: 'apache2', label: 'Apache Web Server' },
                    { id: 'php8.2', label: 'PHP 8.2 (FPM Pool)' },
                    { id: 'php8.4', label: 'PHP 8.4 (FPM Pool)' },
                    { id: 'nodejs', label: 'Node.js (WA Gateway / Laravel Vite)' },
                    { id: 'postgresql', label: 'PostgreSQL Database' },
                    { id: 'pure-ftpd', label: 'Pure-FTPd Server' },
                    { id: 'pdns', label: 'PowerDNS (Lewati jika pakai Cloudflare)' },
                  ].map((item) => (
                    <label key={item.id} className="flex items-center justify-between gap-2 rounded-xl bg-white/80 border border-slate-200 px-3 py-2 cursor-pointer">
                      <span className="flex items-center gap-2">
                        <input type="checkbox" checked={wizardSelected.includes(item.id)} onChange={() => toggleWizardPkg(item.id)} disabled={wizardRunning} />
                        <span>{item.label}</span>
                      </span>
                      {isWizardPkgInstalled(item.id) && <span className="text-[10px] font-semibold px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-700">✓ Terpasang</span>}
                    </label>
                  ))}
                </div>
              </div>
            </div>
            {wizardLogs.length > 0 && (
              <div className="rounded-xl border border-slate-200 bg-slate-900 text-slate-100 p-3 max-h-40 overflow-y-auto text-[11px] font-mono space-y-1">
                {wizardLogs.map((l, i) => <div key={i}>{l}</div>)}
              </div>
            )}
            <div className="flex items-center justify-end gap-2">
              <button onClick={() => setShowWizard(false)} className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs text-slate-600">
                {wizardRunning ? 'Sembunyikan Proses' : 'Nanti Saja'}
              </button>
              <button onClick={runWizardInstall} disabled={wizardRunning || wizardSelected.length === 0} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white font-semibold text-xs px-5 py-2">
                {wizardRunning ? 'Sedang Menginstall...' : `Install ${wizardSelected.length} Paket Terpilih`}
              </button>
            </div>
          </div>
        </div>
      )}
      {/* Pop-up Ringkasan Website, Kredensial Database & WordPress */}
      {siteResultModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/30 backdrop-blur-sm p-4">
          <div className="glass-panel w-full max-w-lg rounded-3xl p-6 space-y-4">
            <div className="flex items-start justify-between">
              <div>
                <h2 className="text-base font-bold text-slate-900">✅ Website Berhasil Dibuat</h2>
                <p className="text-xs text-slate-500 mt-0.5">{siteResultModal.site?.domain} ({siteResultModal.site?.web_engine})</p>
              </div>
              <button onClick={() => setSiteResultModal(null)} className="text-xs px-3 py-1 rounded-xl border border-slate-200 bg-white text-slate-600">Tutup</button>
            </div>
            {siteResultModal.db && (
              <div className="rounded-2xl border border-emerald-200 bg-emerald-50/70 p-4 space-y-2 text-xs">
                <div className="font-bold text-emerald-800">Kredensial Database MariaDB</div>
                {siteResultModal.db.ok ? (
                  <div className="space-y-1.5 font-mono text-[11px] text-slate-800">
                    <div className="flex justify-between gap-2"><span>Host: <strong>localhost</strong></span></div>
                    <div className="flex justify-between items-center gap-2">
                      <span>DB Name: <strong>{siteResultModal.db.dbName}</strong></span>
                      <button type="button" onClick={() => navigator.clipboard?.writeText(siteResultModal.db.dbName)} className="px-2 py-0.5 rounded bg-white border border-slate-200 text-[10px]">Copy</button>
                    </div>
                    <div className="flex justify-between items-center gap-2">
                      <span>DB User: <strong>{siteResultModal.db.dbUser}</strong></span>
                      <button type="button" onClick={() => navigator.clipboard?.writeText(siteResultModal.db.dbUser)} className="px-2 py-0.5 rounded bg-white border border-slate-200 text-[10px]">Copy</button>
                    </div>
                    <div className="flex justify-between items-center gap-2">
                      <span>Password: <strong>{siteResultModal.db.dbPass}</strong></span>
                      <button type="button" onClick={() => navigator.clipboard?.writeText(siteResultModal.db.dbPass)} className="px-2 py-0.5 rounded bg-white border border-slate-200 text-[10px]">Copy</button>
                    </div>
                  </div>
                ) : (
                  <div className="text-rose-700">{siteResultModal.db.error}</div>
                )}
              </div>
            )}
            {siteResultModal.app && (
              <div className={`rounded-2xl border p-3 text-xs ${siteResultModal.app.ok ? 'border-sky-200 bg-sky-50 text-sky-800' : 'border-rose-200 bg-rose-50 text-rose-700'}`}>
                {siteResultModal.app.ok ? `🎉 ${siteResultModal.app.message} — Buka domain Anda untuk melanjutkan setup WordPress dengan kredensial di atas.` : siteResultModal.app.error}
              </div>
            )}
            <div className="flex justify-end gap-2">
              <a href={`http://${siteResultModal.site?.domain}`} target="_blank" rel="noreferrer" className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-medium text-slate-700">Buka Website</a>
              <button onClick={() => setSiteResultModal(null)} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-5 py-2">Selesai</button>
            </div>
          </div>
        </div>
      )}

      {/* Modal Kelola Akses User per Domain */}
      {membersModalDomain && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/35 backdrop-blur-sm p-4">
          <div className="glass-panel w-full max-w-lg rounded-3xl p-6 space-y-4">
            <div className="flex items-start justify-between">
              <div>
                <h2 className="text-base font-bold text-slate-900">Kelola Akses User — {membersModalDomain}</h2>
                <p className="text-xs text-slate-500 mt-0.5">User yang ditambahkan di sini dapat melihat & mengelola domain ini tanpa mengakses domain lain.</p>
              </div>
              <button onClick={() => setMembersModalDomain('')} className="text-xs px-3 py-1 rounded-xl border border-slate-200 bg-white text-slate-600">Tutup</button>
            </div>
            {memberMsg && (
              <div className={`text-xs px-3 py-2 rounded-xl border ${memberMsg.startsWith('❌') ? 'bg-rose-50 border-rose-200 text-rose-700' : 'bg-emerald-50 border-emerald-200 text-emerald-800'}`}>
                {memberMsg}
              </div>
            )}
            <form onSubmit={handleAddWebsiteMember} className="flex flex-wrap gap-2">
              <input
                type="text"
                placeholder="Username user (mis. budi)"
                value={newMemberUsername}
                onChange={(e) => setNewMemberUsername(e.target.value)}
                required
                className="glass-input flex-1 min-w-[160px] rounded-xl px-3 py-2 text-xs text-slate-800"
              />
              <select value={newMemberRole} onChange={(e) => setNewMemberRole(e.target.value)} className="glass-input rounded-xl px-3 py-2 text-xs text-slate-800">
                <option value="editor">Editor (Kelola & Backup)</option>
                <option value="viewer">Viewer (Lihat saja)</option>
              </select>
              <button type="submit" disabled={!!busyKey} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-4 py-2">
                Tambah Akses
              </button>
            </form>
            <div className="rounded-xl border border-slate-200 bg-white/85 divide-y divide-slate-100 max-h-56 overflow-y-auto">
              {websiteMembers.length === 0 ? (
                <div className="p-4 text-center text-xs text-slate-400">Belum ada kolaborator yang diberi akses ke domain ini.</div>
              ) : websiteMembers.map((m) => (
                <div key={m.id} className="flex items-center justify-between px-3.5 py-2.5 text-xs">
                  <div>
                    <span className="font-semibold text-slate-800">{m.username}</span>
                    <span className="text-slate-400 ml-2">{m.email}</span>
                  </div>
                  <div className="flex items-center gap-2">
                    <span className="px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 text-[10px] font-semibold uppercase">{m.role}</span>
                    <button type="button" onClick={() => handleRemoveWebsiteMember(membersModalDomain, m.user_id)} className="px-2 py-1 rounded-lg bg-rose-50 border border-rose-200 text-rose-600 hover:bg-rose-100 text-[11px]">
                      Cabut
                    </button>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* Modal Ubah Password Akun Sendiri */}
      {showPassModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/35 backdrop-blur-sm p-4">
          <form onSubmit={handleSelfChangePassword} className="glass-panel w-full max-w-sm rounded-3xl p-6 space-y-4">
            <div className="flex items-start justify-between">
              <div>
                <h2 className="text-base font-bold text-slate-900">Ubah Password Akun</h2>
                <p className="text-xs text-slate-500 mt-0.5">Akun: {user.username}</p>
              </div>
              <button type="button" onClick={() => setShowPassModal(false)} className="text-xs px-3 py-1 rounded-xl border border-slate-200 bg-white text-slate-600">Tutup</button>
            </div>
            {selfPassMsg && (
              <div className="text-xs px-3 py-2 rounded-xl bg-rose-50 border border-rose-200 text-rose-700">{selfPassMsg}</div>
            )}
            <div className="space-y-3">
              <input type="password" placeholder="Password saat ini" value={oldSelfPass} onChange={(e) => setOldSelfPass(e.target.value)} required className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800" />
              <input type="password" placeholder="Password baru (min 8 karakter)" value={newSelfPass} onChange={(e) => setNewSelfPass(e.target.value)} required minLength={8} className="glass-input w-full rounded-xl px-3 py-2 text-xs text-slate-800" />
            </div>
            <div className="flex justify-end gap-2">
              <button type="button" onClick={() => setShowPassModal(false)} className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs text-slate-600">Batal</button>
              <button type="submit" disabled={!!busyKey} className="rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs px-5 py-2">Simpan Password</button>
            </div>
          </form>
        </div>
      )}

      {/* Modern Glassmorphism Confirm Dialog (pengganti window.confirm bawaan browser) */}
      {uiDialog && (
        <div className="fixed inset-0 z-[60] flex items-center justify-center bg-slate-900/40 backdrop-blur-sm p-4">
          <div className="glass-panel w-full max-w-md rounded-3xl p-6 space-y-4 animate-toast">
            <h2 className="text-base font-bold text-slate-900">{uiDialog.title}</h2>
            <p className="text-xs text-slate-600 leading-relaxed">{uiDialog.message}</p>
            <div className="flex justify-end gap-2 pt-1">
              <button
                type="button"
                onClick={() => { const r = uiDialog.resolve; setUiDialog(null); r(false) }}
                className="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
              >
                Batal
              </button>
              <button
                type="button"
                onClick={() => { const r = uiDialog.resolve; setUiDialog(null); r(true) }}
                className={`rounded-xl px-5 py-2 text-xs font-semibold text-white ${uiDialog.danger ? 'bg-rose-600 hover:bg-rose-500' : 'bg-emerald-600 hover:bg-emerald-500'}`}
              >
                Lanjutkan
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Floating Glass Toast Notifications */}
      {toasts.length > 0 && (
        <div className="fixed top-5 right-5 z-[70] space-y-2 max-w-xs w-full pointer-events-none">
          {toasts.map((t) => (
            <div
              key={t.id}
              className={`animate-toast pointer-events-auto rounded-2xl px-4 py-3 text-xs font-medium shadow-lg backdrop-blur-xl border ${
                t.type === 'error'
                  ? 'bg-rose-50/95 border-rose-200 text-rose-800'
                  : 'bg-emerald-50/95 border-emerald-200 text-emerald-900'
              }`}
            >
              {t.message}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
