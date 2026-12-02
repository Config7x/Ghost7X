/* Ghost7X panel UI: Persian/English, RTL-aware, live over SSE. */
(() => {
  "use strict";

  const I18N = {
    fa: {
      tagline: "پنل مدیریت تونل",
      setup_title: "راه‌اندازی اولیه",
      setup_lead: "یک گذرواژه برای مدیر پنل تعیین کنید. حداقل ۸ نویسه.",
      login_title: "ورود به پنل",
      password: "گذرواژه",
      password_again: "تکرار گذرواژه",
      login: "ورود",
      create: "ایجاد",
      logout: "خروج",
      nav_dashboard: "داشبورد",
      nav_servers: "سرورها",
      nav_tunnels: "تونل‌ها",
      nav_usage: "مصرف",
      nav_logs: "گزارش‌ها",
      nav_health: "سلامت",
      nav_networks: "شبکه‌ها",
      nav_speedtest: "تست سرعت",
      nav_backups: "پشتیبان‌گیری",
      nav_settings: "تنظیمات",
      nav_overview: "نمای کلی",
      nav_test: "تست اتصال",
      nav_terminal: "ترمینال",
      nav_manage: "مدیریت",
      edit_intro: "یک چیز یا همه را عوض کن — تونل یک بار ری‌استارت می‌شود و اگر بالا نیامد برمی‌گردد.",
      accept_udp: "پذیرش UDP",
      accept_udp_hint: "UDP را روی پورت‌های عبور حمل کن.",
      fec_hint: "بسته‌های اضافه افت را جبران می‌کنند. هر دو سر باید یکی باشند.",
      nothing_changed: "هنوز چیزی عوض نشده.",
      changes_pending: "تغییراتی هست که ذخیره نشده.",
      cancel: "لغو",
      disk: "دیسک",
      swap: "سواپ",
      not_configured: "پیکربندی نشده",
      last_22: "در ۲۲ خوانش آخر",
      history: "سوابق",
      restart_all: "ری‌استارت همه",
      ov_lead: "وضعیت کلی پنل.",
      ov_traffic: "ترافیک امروز",
      manage_lead: "سرورها، شبکه‌ها، مصرف و تنظیمات پنل.",
      terminal_lead: "رویدادهای پنل و ایجنت‌ها، جدیدترین اول.",
      no_limit: "۰ یعنی بدون محدودیت.",
      help: "راهنما",
      help_lead: "راهنمای کوتاه هر بخش پنل.",
      map: "نقشه زنده",
      map_lead: "سرورها و تونل‌ها با وضعیت لحظه‌ای.",
      quota: "سهمیه ماهانه",
      quota_used: "مصرف این ماه",
      quota_gb: "سهمیه (گیگابایت)",
      rate_mbps: "محدودیت سرعت (Mbps)",
      quota_hint: "۰ یعنی بدون سهمیه. عبور از سهمیه تونل را خودکار خاموش می‌کند.",
      rename: "تغییر نام",
      rename_lead: "نام نمایشی تازه (حداکثر ۴۸ نویسه):",
      name_too_long: "نام حداکثر ۴۸ نویسه است.",
      speedtest: "تست سرعت",
      start_test: "شروع تست",
      speedtest_page_lead: "تست از مسیر واقعی تونل اجرا می‌شود: چند استریم رمزگذاری‌شده تا سینک خروجی.",
      streams: "استریم",
      seconds: "ثانیه",
      best: "اوج",
      p95: "صدک ۹۵",
      idle_rtt: "RTT بی‌بار",
      recommend: "پیشنهاد",
      linktest: "تست لینک",
      linktest_lead: "RTT، افت و پیشنهاد ترنسپورت را بین دو سرور می‌سنجد.",
      no_networks: "هنوز شبکه‌ای ساخته نشده است.",
      new_network: "شبکه تازه",
      network: "شبکه",
      kind: "نوع",
      a_server: "سرور اول",
      b_server: "سرور دوم",
      a_address: "آدرس تونل سرور اول",
      b_address: "آدرس تونل سرور دوم",
      vni: "VNI",
      mtu: "MTU",
      endpoints: "نقطه‌های عمومی",
      link_up: "بالا",
      link_down: "پایین",
      link_error: "خطا",
      palette_hint: "رفتن به بخش یا تونل… (Ctrl+K)",
      tour_lead: "همه‌ی بخش‌ها از نوار بالای صفحه در دسترس است. با Ctrl+K سریع جابه‌جا شوید.",
      tour_ok: "شروع",
      acme: "گواهی HTTPS",
      acme_lead: "دامنه و ایمیل را برای گواهی خودکار Let's Encrypt وارد کنید؛ بعد از ذخیره، پنل را یک بار ری‌استارت کنید.",
      domain: "دامنه",
      email: "ایمیل",
      acme_on: "گواهی خودکار فعال",
      restart_needed: "برای اعمال، پنل را ری‌استارت کنید.",
      period: "بازه",
      panel: "پنل",
      daily: "مصرف روزانه",
      date: "تاریخ",
      refresh: "به‌روزرسانی",
      checks: "بررسی‌ها",
      down: "قطع",
      all: "همه",
      telegram: "ربات تلگرام",
      telegram_lead: "ربات مدیریت پنل. فقط چت‌های مجاز دستور می‌گیرند؛ توکن جز چهار رقم آخر نمایش داده نمی‌شود.",
      token: "توکن ربات",
      admins: "چت‌های مجاز",
      proxy: "پروکسی",
      api_base: "آدرس API",
      pair: "کد جفت‌سازی",
      send_test: "پیام آزمایشی",
      tg_running: "ربات در حال اجراست",
      tg_disabled: "ربات تنظیم نشده است",
      tg_error: "ربات متوقف شد",
      tg_pair_lead: "در تلگرام این دستور را به ربات بفرستید:",
      tg_sent: "پیام آزمایشی ارسال شد",
      raw_carrier: "این ترنسپورت به دسترسی root و CAP_NET_RAW نیاز دارد",
      direct_only: "این ترنسپورت فقط در حالت مستقیم کار می‌کند",
      per_tunnel: "به تفکیک تونل",
      all_tunnels: "همه تونل‌ها",
      last_24h: "۲۴ ساعت گذشته",
      last_7d: "۷ روز گذشته",
      today_rx: "دریافت امروز",
      loading: "در حال بارگذاری…",
      no_data: "داده‌ای نیست",
      diagnose: "تشخیص",
      diagnose_lead: "بررسی سلامت تونل‌ها روی ایجنت‌ها اجرا می‌شود و نتیجه در همین صفحه نشان داده می‌شود.",
      diagnose_started: "درخواست تشخیص ارسال شد",
      health_lead: "وضعیت هر تونل: ترنسپورت فعال، تأخیر، افت بسته و آخرین هشدار.",
      rtt: "تأخیر",
      loss: "افت بسته",
      tunnel: "تونل",
      server: "سرور",
      logs_lead: "رویدادهای پنل و ایجنت‌ها، جدیدترین اول.",
      filter: "فیلتر",
      backups_lead: "پشتیبان رمزگذاری‌شده کل پنل (سرورها، تونل‌ها، تنظیمات) و بازگردانی آن.",
      updates: "به‌روزرسانی",
      updates_lead: "نسخه فعلی پنل و ایجنت‌ها. به‌روزرسانی با اجرای دوباره اسکریپت نصب انجام می‌شود.",
      version_label: "نسخه",
      apply: "اعمال",
      download_again: "دانلود مجدد",
      servers_total: "سرورها",
      online: "آنلاین",
      tunnels_up: "تونل فعال",
      today_tx: "ارسال امروز",
      today_rx: "دریافت امروز",
      traffic_24h: "ترافیک ۲۴ ساعت",
      tunnels: "تونل‌ها",
      no_tunnels: "هنوز تونلی ساخته نشده است.",
      name: "نام",
      state: "وضعیت",
      transport: "حامل",
      active: "حامل فعال",
      rtt: "تأخیر",
      loss: "افت",
      conns: "اتصال",
      actions: "عملیات",
      add_server: "افزودن سرور",
      server: "سرور",
      role: "نقش",
      address: "آدرس",
      cpu: "پردازنده",
      ram: "حافظه",
      version: "نسخه",
      last_seen: "آخرین اتصال",
      install_cmd: "فرمان نصب",
      rotate: "کلید تازه",
      reconnect: "اتصال مجدد",
      reconnect_lead: "نام، آدرس و تونل‌ها می‌مانند؛ کلید قدیمی ایجنت باطل و فرمان نصب تازه صادر می‌شود.",
      reverse_agent: "اتصال معکوس",
      reverse_short_on: "معکوس: روشن",
      reverse_short_off: "معکوس: خاموش",
      agent_port: "پورت ایجنت",
      link_transport: "حامل لینک",
      check_updates: "بررسی به‌روزرسانی",
      update_panel: "به‌روزرسانی پنل",
      update_agents: "به‌روزرسانی ایجنت‌ها",
      up_to_date: "همه چیز به‌روز است.",
      update_available: "نسخه تازه موجود است",
      major_confirm: "این یک تغییر نسخه major است. ادامه می‌دهید؟",
      panel_restarting: "پنل در حال راه‌اندازی مجدد با نسخه تازه است…",
      remove: "حذف",
      copy: "کپی",
      copied: "کپی شد",
      copy_manual: "کپی خودکار نشد؛ متن را انتخاب کنید",
      new_tunnel: "تونل تازه",
      entry: "سرور ورودی",
      exit: "سرور خروجی",
      direction: "جهت",
      direct: "مستقیم",
      reverse: "معکوس",
      carrier_port: "پورت حامل",
      forwards: "پورت‌های عبور",
      listen_port: "پورت شنود",
      protocol: "پروتکل",
      backends: "مقصدها",
      add_forward: "افزودن پورت",
      preflight: "بررسی پیش‌نیاز",
      create_tunnel: "ساخت تونل",
      toggle: "فعال/غیرفعال",
      restart: "ری‌استارت",
      logs: "گزارش",
      events: "رویدادها",
      no_events: "رویدادی نیست.",
      language: "زبان",
      change_password: "تغییر گذرواژه",
      current_password: "گذرواژه کنونی",
      new_password: "گذرواژه تازه",
      backup: "پشتیبان‌گیری",
      backup_lead: "یک عبارت عبور (حداقل ۱۲ نویسه) برای رمزگذاری فایل پشتیبان.",
      export: "دریافت پشتیبان",
      import: "بازگردانی",
      sessions: "نشست‌ها",
      close: "بستن",
      save: "ذخیره",
      confirm_delete: "حذف شود؟ این کار برگشت‌پذیر نیست.",
      failed: "خطا",
      check: "بررسی",
      problems: "مشکل",
      down_reason: "علت قطعی",
      uptime: "مدت اجرا",
      empty_servers: "ابتدا دو سرور (ورودی و خروجی) اضافه کنید.",
      need_two: "برای ساخت تونل دست‌کم دو سرور لازم است.",
      role_entry: "ورودی",
      role_exit: "خروجی",
      role_both: "هر دو",
      st_up: "بالا",
      st_down: "پایین",
      st_connecting: "در حال اتصال",
      st_degraded: "ضعیف",
      st_stopped: "متوقف",
      st_paused: "موقتاً متوقف",
      appearance: "ظاهر",
      appearance_hint: "تم و رنگ فقط در همین مرورگر ذخیره می‌شود.",
      theme: "تم",
      theme_dark: "تیره",
      theme_light: "روشن",
      accent: "رنگ",
      all_ok: "همه سالم‌اند",
      live_now: "زنده",
      legend_unknown: "نامشخص",
      map_click_hint: "روی یک تونل یا سرور بزنید.",
      empty_servers_title: "هنوز سروری اضافه نشده",
      empty_servers_lead: "دو سرور اضافه کنید — یکی ورودی (ایران) و یکی خروجی (خارج) — تا اولین تونل را بسازید.",
      empty_tunnels_lead: "هنوز تونلی ساخته نشده است. از بخش تونل‌ها اولین تونل را بسازید.",
      server_summary: "خلاصه سرور",
      tunnel_detail: "جزئیات تونل",
      view_all: "مشاهده همه",
      total: "مجموع",
      expires: "توکن نصب موقت است؛ هرچه زودتر روی سرور اجرا کنید.",
      no_ping: "بدون پینگ",
      load: "بار",
      readings: "خوانش",
      up_for: "فعال",
      preset: "پیش‌فرض",
      preset_backpack: "بک‌پک",
      theme_night: "شب",
      theme_dawn: "سپیده‌دم",
      server_strip: "سرور",
      download: "دانلود",
      upload: "آپلود",
      legend_flowing: "جاری",
      legend_broken: "شکسته",
      legend_stopped: "متوقف",
      map_throughput: "گذردهی اکنون",
      map_flowing: "تونل‌های جاری",
      map_online: "سرورهای آنلاین",
      live: "زنده",
      paused: "متوقف",
      edit_tunnel: "ویرایش تونل",
      save_changes: "ذخیره تغییرات",
      profile: "پیش‌فرض عملکرد",
      profile_balanced: "متعادل",
      profile_ultraspeed: "فوق‌سریع",
      profile_gaming: "بازی",
      profile_hint_balanced: "متعادل: MSS 1360، بدون FEC، بدون تکثیر.",
      profile_hint_ultraspeed: "فوق‌سریع: MSS 1400، ‏FEC 10/2، تکثیر ۱.",
      profile_hint_gaming: "بازی: MSS 1280، ‏FEC 10/3، تکثیر ۲، ‏DSCP 46.",
      profile_warn_gaming: "پیش‌فرض «بازی» روی هیچ ترنسپورتی ذخیره نمی‌شود: روی UDP به‌خاطر DSCP 46 و روی TCP به‌خاطر تکثیر رد می‌شود. «متعادل» را انتخاب کن.",
      profile_warn_ultraspeed: "«فوق‌سریع» روی ترنسپورت TCP ذخیره نمی‌شود (تکثیر روی TCP بی‌اثر است). ترنسپورت UDP انتخاب کن یا «متعادل» را بزن.",
      profile_warn_dup: "تکثیر پاکت روی ترنسپورت TCP بی‌اثر است و پنل ذخیره را رد می‌کند. یا ۰ بگذار یا ترنسپورت UDP انتخاب کن.",
      fec: "تصحیح خطا (FEC)",
      adaptive_fec: "FEC تطبیقی",
      smart_path: "مسیر هوشمند",
      smart_path_hint: "اجازه بده پنل خودش سریع‌ترین تونل گروه را برای اتصال‌های تازه انتخاب کند.",
      duplicate: "تکثیر پاکت‌های کوچک",
      restart_every: "ری‌استارت دوره‌ای (دقیقه)",
      mss: "MSS",
      mss_hint: "MTU از پیش‌فرض عملکرد می‌آید؛ MSS را اینجا دقیق کن. ۰ یعنی پیش‌فرض.",
      udp_note: "پذیرش UDP برای هر فوروارد جداگانه از ستون پروتکل تنظیم می‌شود.",
      more_options: "گزینه‌های بیشتر",
      mimicry: "استتار",
      rotate_seconds: "چرخش استتار (ثانیه)",
      time_key_seconds: "کلید زمانی (ثانیه)",
      sealed_quic: "QUIC مهرشده",
      ws_path: "مسیر WebSocket",
      ws_host: "هاست WebSocket",
      tls_mode: "حالت TLS",
      health_probe: "پایش سلامت",
      edit_saved: "تونل به‌روز شد.",
      smart_group: "گروه هوشمند",
      fallbacks: "فال‌بک‌ها",
    },
    en: {
      tagline: "Tunnel control panel",
      setup_title: "First-run setup",
      setup_lead: "Choose the admin password. At least 8 characters.",
      login_title: "Sign in",
      password: "Password",
      password_again: "Repeat password",
      login: "Sign in",
      create: "Create",
      logout: "Sign out",
      nav_dashboard: "Dashboard",
      nav_servers: "Servers",
      nav_tunnels: "Tunnels",
      nav_usage: "Usage",
      nav_logs: "Logs",
      nav_health: "Health",
      nav_networks: "Networks",
      nav_speedtest: "Speed test",
      nav_backups: "Backups",
      nav_settings: "Settings",
      nav_overview: "Overview",
      nav_test: "Connection test",
      nav_terminal: "Terminal",
      nav_manage: "Manage",
      edit_intro: "Change one thing or all of them — the tunnel restarts once, and reverts if it will not come back up.",
      accept_udp: "Accept UDP",
      accept_udp_hint: "Carry UDP over the forwarded ports.",
      fec_hint: "Spare packets repair loss. Both ends must match.",
      nothing_changed: "Nothing changed yet.",
      changes_pending: "You have unsaved changes.",
      cancel: "Cancel",
      disk: "Disk",
      swap: "Swap",
      not_configured: "not configured",
      last_22: "in the last 22 readings",
      history: "History",
      restart_all: "Restart all",
      ov_lead: "Panel at a glance.",
      ov_traffic: "Traffic today",
      manage_lead: "Servers, networks, usage and panel settings.",
      terminal_lead: "Panel and agent events, newest first.",
      no_limit: "0 is no limit.",
      help: "Help",
      help_lead: "A short guide to every panel section.",
      map: "Live map",
      map_lead: "Servers and tunnels with their current state.",
      quota: "Monthly quota",
      quota_used: "Used this month",
      quota_gb: "Quota (GB)",
      rate_mbps: "Rate limit (Mbps)",
      quota_hint: "0 means no quota. Passing the quota turns the tunnel off automatically.",
      rename: "Rename",
      rename_lead: "New display name (up to 48 characters):",
      name_too_long: "A name can be at most 48 characters.",
      speedtest: "Speed test",
      start_test: "Start test",
      speedtest_page_lead: "The test runs through the real tunnel: several encrypted streams to the exit sink.",
      streams: "Streams",
      seconds: "Seconds",
      best: "Best",
      p95: "95th percentile",
      idle_rtt: "Idle RTT",
      recommend: "Recommendation",
      linktest: "Link test",
      linktest_lead: "Measures RTT and loss between two servers and suggests a carrier.",
      no_networks: "No private networks yet.",
      new_network: "New network",
      network: "Network",
      kind: "Kind",
      a_server: "First server",
      b_server: "Second server",
      a_address: "First tunnel address",
      b_address: "Second tunnel address",
      vni: "VNI",
      mtu: "MTU",
      endpoints: "Public endpoints",
      link_up: "up",
      link_down: "down",
      link_error: "error",
      palette_hint: "Go to a section or tunnel… (Ctrl+K)",
      tour_lead: "Every section is in the tab bar at the top. Press Ctrl+K to jump anywhere.",
      tour_ok: "Start",
      acme: "HTTPS certificate",
      acme_lead: "Set a domain and email for an automatic Let's Encrypt certificate; restart the panel once after saving.",
      domain: "Domain",
      email: "Email",
      acme_on: "Automatic certificate is on",
      restart_needed: "Restart the panel to apply.",
      period: "Period",
      panel: "Panel",
      daily: "Daily usage",
      date: "Date",
      refresh: "Refresh",
      checks: "Checks",
      down: "Down",
      all: "All",
      telegram: "Telegram bot",
      telegram_lead: "The panel's management bot. Only allowed chats get commands; the token is shown by its last four characters only.",
      token: "Bot token",
      admins: "Allowed chats",
      proxy: "Proxy",
      api_base: "API base",
      pair: "Pairing code",
      send_test: "Test message",
      tg_running: "Bot is running",
      tg_disabled: "Bot is not configured",
      tg_error: "Bot stopped",
      tg_pair_lead: "Send this command to the bot in Telegram:",
      tg_sent: "Test message sent",
      raw_carrier: "This transport needs root and CAP_NET_RAW",
      direct_only: "This transport only runs in direct mode",
      per_tunnel: "Per tunnel",
      all_tunnels: "All tunnels",
      last_24h: "Last 24 hours",
      last_7d: "Last 7 days",
      today_rx: "Received today",
      loading: "Loading…",
      no_data: "No data",
      diagnose: "Diagnose",
      diagnose_lead: "Runs health checks through the agents and shows the result on this page.",
      diagnose_started: "Diagnosis requested",
      health_lead: "Each tunnel: active transport, latency, packet loss and last alert.",
      loss: "Packet loss",
      tunnel: "Tunnel",
      server: "Server",
      logs_lead: "Panel and agent events, newest first.",
      filter: "Filter",
      backups_lead: "Encrypted backup of the whole panel (servers, tunnels, settings) and restoring it.",
      updates: "Updates",
      updates_lead: "Current panel and agent versions. Update by running the install script again.",
      version_label: "Version",
      apply: "Apply",
      download_again: "Download again",
      servers_total: "Servers",
      online: "online",
      tunnels_up: "tunnels up",
      today_tx: "Sent today",
      today_rx: "Received today",
      traffic_24h: "Traffic, last 24h",
      tunnels: "Tunnels",
      no_tunnels: "No tunnels yet.",
      name: "Name",
      state: "State",
      transport: "Carrier",
      active: "Active carrier",
      rtt: "RTT",
      loss: "Loss",
      conns: "Conns",
      actions: "Actions",
      add_server: "Add server",
      server: "Server",
      role: "Role",
      address: "Address",
      cpu: "CPU",
      ram: "RAM",
      version: "Version",
      last_seen: "Last seen",
      install_cmd: "Install command",
      rotate: "New key",
      reconnect: "Reconnect",
      reconnect_lead: "Name, address and tunnels stay; the old agent key is revoked and a fresh install command is issued.",
      reverse_agent: "Reverse agent",
      reverse_short_on: "reverse: on",
      reverse_short_off: "reverse: off",
      agent_port: "Agent port",
      link_transport: "Link carrier",
      check_updates: "Check for updates",
      update_panel: "Update panel",
      update_agents: "Update agents",
      up_to_date: "Everything is up to date.",
      update_available: "New version available",
      major_confirm: "This is a major version change. Continue?",
      panel_restarting: "The panel is restarting with the new version…",
      remove: "Delete",
      copy: "Copy",
      copied: "Copied",
      copy_manual: "Auto-copy failed; select the text manually",
      new_tunnel: "New tunnel",
      entry: "Entry server",
      exit: "Exit server",
      direction: "Direction",
      direct: "Direct",
      reverse: "Reverse",
      carrier_port: "Carrier port",
      forwards: "Forwarded ports",
      listen_port: "Listen port",
      protocol: "Protocol",
      backends: "Backends",
      add_forward: "Add port",
      preflight: "Preflight",
      create_tunnel: "Create tunnel",
      toggle: "Enable/disable",
      restart: "Restart",
      logs: "Logs",
      events: "Events",
      no_events: "No events.",
      language: "Language",
      change_password: "Change password",
      current_password: "Current password",
      new_password: "New password",
      backup: "Backup",
      backup_lead: "Pick a passphrase (12+ characters) to encrypt the backup.",
      export: "Download backup",
      import: "Restore",
      sessions: "Sessions",
      close: "Close",
      save: "Save",
      confirm_delete: "Delete? This cannot be undone.",
      failed: "Error",
      check: "Check",
      problems: "problem",
      down_reason: "Down reason",
      uptime: "Uptime",
      empty_servers: "Add two servers (entry and exit) first.",
      need_two: "Creating a tunnel needs at least two servers.",
      role_entry: "entry",
      role_exit: "exit",
      role_both: "both",
      st_up: "up",
      st_down: "down",
      st_connecting: "connecting",
      st_degraded: "degraded",
      st_stopped: "stopped",
      st_paused: "paused",
      appearance: "Appearance",
      appearance_hint: "Theme and accent are saved in this browser only.",
      theme: "Theme",
      theme_dark: "Dark",
      theme_light: "Light",
      accent: "Accent",
      all_ok: "All healthy",
      live_now: "Live",
      legend_unknown: "Unknown",
      map_click_hint: "Tap a tunnel or a server.",
      empty_servers_title: "No servers yet",
      empty_servers_lead: "Add two servers — one entry (Iran) and one exit (abroad) — then build your first tunnel.",
      empty_tunnels_lead: "No tunnels yet. Build the first one from the Tunnels section.",
      server_summary: "Server summary",
      tunnel_detail: "Tunnel details",
      view_all: "View all",
      total: "Total",
      expires: "The install token is short-lived; run it on the server soon.",
      no_ping: "No ping",
      load: "Load",
      readings: "readings",
      up_for: "up",
      preset: "Preset",
      preset_backpack: "BackPack",
      theme_night: "Night",
      theme_dawn: "Dawn",
      server_strip: "SERVER",
      download: "Download",
      upload: "Upload",
      legend_flowing: "Flowing",
      legend_broken: "Broken",
      legend_stopped: "Stopped",
      map_throughput: "Throughput now",
      map_flowing: "Tunnels flowing",
      map_online: "Servers online",
      live: "Live",
      paused: "Paused",
      edit_tunnel: "Edit tunnel",
      save_changes: "Save changes",
      profile: "Performance preset",
      profile_balanced: "Balanced",
      profile_ultraspeed: "Ultra speed",
      profile_gaming: "Gaming",
      profile_hint_balanced: "Balanced: MSS 1360, no FEC, no duplication.",
      profile_hint_ultraspeed: "Ultra speed: MSS 1400, FEC 10/2, duplication 1.",
      profile_hint_gaming: "Gaming: MSS 1280, FEC 10/3, duplication 2, DSCP 46.",
      profile_warn_gaming: "The Gaming preset cannot be saved on any transport: rejected for DSCP 46 on UDP and for duplication on TCP. Pick Balanced.",
      profile_warn_ultraspeed: "Ultra speed cannot be saved on a TCP transport (duplication does nothing on TCP). Pick a UDP transport or Balanced.",
      profile_warn_dup: "Packet duplication does nothing on a TCP transport and the panel refuses to save. Set it to 0 or pick a UDP transport.",
      fec: "Error correction (FEC)",
      adaptive_fec: "Adaptive FEC",
      smart_path: "Smart Path",
      smart_path_hint: "Let the panel pick the fastest tunnel in the group for new connections.",
      duplicate: "Small-packet duplication",
      restart_every: "Restart every (minutes)",
      mss: "MSS",
      mss_hint: "MTU comes from the performance preset; fine-tune MSS here. 0 means default.",
      udp_note: "UDP is accepted per forward, from the protocol column.",
      more_options: "More options",
      mimicry: "Disguise",
      rotate_seconds: "Rotate disguise (seconds)",
      time_key_seconds: "Time key (seconds)",
      sealed_quic: "Sealed QUIC",
      ws_path: "WebSocket path",
      ws_host: "WebSocket host",
      tls_mode: "TLS mode",
      health_probe: "Health probe",
      edit_saved: "Tunnel updated.",
      smart_group: "Smart group",
      fallbacks: "Fallbacks",
    },
  };

  const TRANSPORTS = [
    "auto", "tcpmux", "tcp", "ws", "wss", "ws-mux", "wss-mux", "quic", "kcp",
    "udp-kcp-fec", "udp", "pck", "stealth", "paqet", "xdi", "ip-spoof",
  ];
  // Carriers that need CAP_NET_RAW and the one that only runs in direct mode.
  const RAW_TRANSPORTS = ["paqet", "xdi", "ip-spoof"];
  const DIRECT_ONLY_TRANSPORTS = ["ip-spoof"];

  const S = {
    lang: localStorage.getItem("g7x.lang") || "fa",
    csrf: "",
    state: null,
    view: "tunnels",
    preset: null,
    es: null,
  };

  // Client-side RTT ring buffer: the API exposes no ping history, so the
  // tunnel sparkline is built from the RTT values each SSE state push
  // already delivers (last ~30 readings per tunnel). No Go/API change.
  const rttHist = {};
  const rttLastPush = {};
  function ingestState(st) {
    S.state = st;
    const now = Date.now();
    (st.tunnels || []).forEach((x) => {
      const r = Number((x.status || {}).rtt_ms);
      if (!r) return;
      const hist = rttHist[x.id] || (rttHist[x.id] = []);
      if (hist.length && hist[hist.length - 1] === r && now - (rttLastPush[x.id] || 0) < 1500) return;
      hist.push(r);
      if (hist.length > 30) hist.shift();
      rttLastPush[x.id] = now;
    });
  }
  function uptimeStr(sec) {
    sec = Math.max(0, Math.round(Number(sec) || 0));
    if (sec < 60) return sec + "s";
    const m = Math.floor(sec / 60);
    if (m < 60) return m + "m";
    const h = Math.floor(m / 60);
    if (h < 48) return h + "h" + (m % 60 ? " " + (m % 60) + "m" : "");
    return Math.floor(h / 24) + "d" + (h % 24 ? " " + (h % 24) + "h" : "");
  }

  const $app = document.getElementById("app");
  const $toast = document.getElementById("toast");

  const t = (k) => (I18N[S.lang] && I18N[S.lang][k]) || I18N.en[k] || k;
  const dir = () => (S.lang === "fa" ? "rtl" : "ltr");

  // Ghost mark (from assets/logo.svg) and the inline icon set. Icons are
  // stroke SVGs, no emoji, no external assets.
  const GHOST_SVG = `<svg viewBox="0 0 128 128" role="img" aria-label="Ghost7X"><defs><linearGradient id="g7xg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#8b5cf6"/><stop offset="1" stop-color="#06b6d4"/></linearGradient></defs><path fill="url(#g7xg)" d="M64 8C40 8 22 28 22 52v48a14 14 0 0 0 28 0 14 14 0 0 0 28 0 14 14 0 0 0 28 0V52C106 28 88 8 64 8Z"/><ellipse cx="48" cy="52" rx="7" ry="9" fill="#0f172a"/><ellipse cx="80" cy="52" rx="7" ry="9" fill="#0f172a"/><ellipse cx="64" cy="74" rx="5" ry="7" fill="#0f172a" opacity="0.8"/></svg>`;

  const _ic = (inner) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${inner}</svg>`;
  const ICONS = {
    dashboard: _ic('<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>'),
    servers: _ic('<rect x="4" y="3" width="16" height="18" rx="2"/><path d="M8 7.5h8M8 12h8M8 16.5h5"/>'),
    tunnels: _ic('<circle cx="4" cy="12" r="1.7" fill="currentColor" stroke="none"/><path d="M6 12h11M14 7.5l4.5 4.5L14 16.5"/>'),
    networks: _ic('<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3.6 3 14.4 0 18M12 3c-3 3.6-3 14.4 0 18"/>'),
    speedtest: _ic('<path d="M4 15a8 8 0 1 1 16 0"/><path d="M12 15l4.2-5.2"/><path d="M3 19h18"/>'),
    usage: _ic('<path d="M5 20v-6M11 20V6M17 20v-9"/><path d="M3 20h18"/>'),
    logs: _ic('<path d="M9 6h12M9 12h12M9 18h12"/><circle cx="4.5" cy="6" r="1" fill="currentColor" stroke="none"/><circle cx="4.5" cy="12" r="1" fill="currentColor" stroke="none"/><circle cx="4.5" cy="18" r="1" fill="currentColor" stroke="none"/>'),
    health: _ic('<path d="M3 12h4l3 8 4-16 3 8h4"/>'),
    settings: _ic('<circle cx="12" cy="12" r="3.2"/><path d="M12 2.8v3M12 18.2v3M2.8 12h3M18.2 12h3M5.5 5.5l2.1 2.1M16.4 16.4l2.1 2.1M18.5 5.5l-2.1 2.1M7.6 16.4l-2.1 2.1"/>'),
    help: _ic('<circle cx="12" cy="12" r="9"/><path d="M9.6 9.3a2.6 2.6 0 1 1 3.5 2.4c-.8.35-1.1.8-1.1 1.6"/><circle cx="12" cy="17" r=".7" fill="currentColor" stroke="none"/>'),
    theme: _ic('<circle cx="12" cy="12" r="9"/><path d="M12 3a9 9 0 0 1 0 18z" fill="currentColor" stroke="none" opacity=".45"/>'),
    logout: _ic('<path d="M14 4H6a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h8"/><path d="M10 12h11M17.5 8l4 4-4 4"/>'),
    bell: _ic('<path d="M18 9a6 6 0 1 0-12 0c0 6-2.5 7-2.5 7h17S18 15 18 9"/><path d="M10 20a2.2 2.2 0 0 0 4 0"/>'),
    edit: _ic('<path d="M4 20l1-4L16.5 4.5a2.1 2.1 0 0 1 3 3L8 19l-4 1z"/>'),
    copy: _ic('<rect x="8" y="8" width="12" height="12" rx="2"/><path d="M5 15V5a2 2 0 0 1 2-2h10"/>'),
  };
  const icon = (name) => ICONS[name] || "";

  // Theme + accent (BackPack-style: header popover, localStorage only — the
  // settings API rejects unknown keys, so nothing is sent to the backend).
  const ACCENTS = [
    { id: "azure", c: "#41bbd9" },
    { id: "signal", c: "#4cc38a" },
    { id: "violet", c: "#a78bfa" },
    { id: "ember", c: "#f6511d" },
  ];
  function applyTheme() {
    const root = document.documentElement;
    root.dataset.theme = localStorage.getItem("g7x.theme") || "dark";
    root.dataset.accent = localStorage.getItem("g7x.accent") || "azure";
  }
  function setTheme(th) { localStorage.setItem("g7x.theme", th); applyTheme(); syncAppearance(); }
  function setAccent(ac) { localStorage.setItem("g7x.accent", ac); applyTheme(); syncAppearance(); }
  function syncAppearance() {
    const th = localStorage.getItem("g7x.theme") || "dark";
    const ac = localStorage.getItem("g7x.accent") || "azure";
    document.querySelectorAll("[data-theme-opt]").forEach((b) => {
      const on = b.dataset.themeOpt === th;
      b.classList.toggle("on", on);
      b.classList.toggle("active", on);
    });
    document.querySelectorAll("[data-accent-opt]").forEach((b) => {
      const on = b.dataset.accentOpt === ac;
      b.classList.toggle("on", on);
      b.setAttribute("aria-pressed", on ? "true" : "false");
    });
  }
  function bindAppearance(root) {
    if (!root) return;
    root.querySelectorAll("[data-theme-opt]").forEach((b) => {
      b.addEventListener("click", () => setTheme(b.dataset.themeOpt));
    });
    root.querySelectorAll("[data-accent-opt]").forEach((b) => {
      b.addEventListener("click", () => setAccent(b.dataset.accentOpt));
    });
    root.querySelectorAll("[data-preset]").forEach((b) => {
      b.addEventListener("click", () => {
        if (b.dataset.preset === "backpack") { setTheme("dark"); setAccent("azure"); }
      });
    });
    syncAppearance();
  }

  function esc(v) {
    return String(v == null ? "" : v).replace(/[&<>"']/g, (c) => ({
      "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
    }[c]));
  }

  function bytes(n) {
    n = Number(n) || 0;
    const u = ["B", "KB", "MB", "GB", "TB"];
    let i = 0;
    while (n >= 1024 && i < u.length - 1) { n /= 1024; i++; }
    return (i === 0 ? n : n.toFixed(n < 10 ? 1 : 0)) + " " + u[i];
  }

  function when(v) {
    if (!v) return "—";
    const d = new Date(v);
    if (isNaN(d.getTime()) || d.getFullYear() < 2000) return "—";
    return d.toLocaleString(S.lang === "fa" ? "fa-IR" : "en-GB", { dateStyle: "short", timeStyle: "short" });
  }

  // day renders a usage bucket timestamp (unix seconds) as a short date.
  function day(v) {
    const d = new Date((Number(v) || 0) * 1000);
    if (isNaN(d.getTime()) || d.getFullYear() < 2000) return "—";
    return d.toLocaleDateString(S.lang === "fa" ? "fa-IR" : "en-GB", { month: "short", day: "numeric" });
  }

  function toast(msg, kind) {
    $toast.textContent = msg;
    $toast.className = "toast " + (kind || "");
    $toast.hidden = false;
    clearTimeout(toast._t);
    toast._t = setTimeout(() => { $toast.hidden = true; }, 3200);
  }

  // Copies text to the clipboard. The panel is served over plain HTTP, so
  // navigator.clipboard is usually unavailable (insecure context): fall back
  // to a temporary textarea + execCommand, and finally leave the user to
  // select the text by hand (long-press on mobile).
  async function copyText(text, btn) {
    let ok = false;
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(text);
        ok = true;
      }
    } catch { /* fall through to the legacy path */ }
    if (!ok) {
      try {
        const ta = document.createElement("textarea");
        ta.value = text;
        ta.setAttribute("readonly", "");
        ta.style.cssText = "position:fixed;opacity:0;top:0;left:0;";
        document.body.appendChild(ta);
        ta.select();
        ok = document.execCommand("copy");
        ta.remove();
      } catch { ok = false; }
    }
    if (ok) {
      toast(t("copied"));
      if (btn) {
        const old = btn.textContent;
        btn.textContent = t("copied");
        setTimeout(() => { btn.textContent = old; }, 2000);
      }
    } else {
      toast(t("copy_manual"));
    }
    return ok;
  }

  // One delegated handler for every [data-copy] button (modals included):
  // copies the text of the element its selector points at.
  document.addEventListener("click", (ev) => {
    const b = ev.target && ev.target.closest ? ev.target.closest("[data-copy]") : null;
    if (!b) return;
    const el = b.dataset.copy ? document.querySelector(b.dataset.copy) : null;
    const text = el ? el.textContent : "";
    if (text) copyText(text, b);
  });

  async function api(method, path, body, raw) {
    const opt = { method, headers: {}, credentials: "same-origin" };
    if (S.csrf) opt.headers["X-CSRF"] = S.csrf;
    if (body !== undefined) {
      opt.headers["Content-Type"] = "application/json";
      opt.body = JSON.stringify(body);
    }
    const res = await fetch(path, opt);
    if (raw) {
      if (!res.ok) throw new Error((await res.text()) || res.statusText);
      return res;
    }
    let data = null;
    const text = await res.text();
    if (text) { try { data = JSON.parse(text); } catch { data = { error: text }; } }
    if (!res.ok) {
      const err = new Error((data && (data.error || data.message)) || res.statusText);
      err.status = res.status;
      err.data = data;
      throw err;
    }
    return data;
  }

  // ---- auth -------------------------------------------------------------

  async function boot() {
    applyTheme();
    let session;
    try {
      session = await api("GET", "/api/session");
    } catch (e) {
      $app.innerHTML = `<div class="boot">${esc(e.message)}</div>`;
      return;
    }
    if (session && session.lang) S.lang = session.lang;
    applyDir();
    if (session && session.authenticated) {
      S.csrf = session.csrf || "";
      if (!S.csrf) return renderLogin();
      return renderApp();
    }
    if (session && session.setup_needed) return renderSetup();
    renderLogin();
  }

  function applyDir() {
    document.documentElement.lang = S.lang;
    document.documentElement.dir = dir();
  }

  function renderSetup() {
    $app.innerHTML = `
      <div class="auth">
        <form class="card" id="setup-form">
          <div class="brand"><span class="logo">${GHOST_SVG}</span><span>Ghost7X</span></div>
          <h1>${esc(t("setup_title"))}</h1>
          <p class="hint">${esc(t("setup_lead"))}</p>
          <label class="field"><span>${esc(t("password"))}</span>
            <input type="password" id="pw" autocomplete="new-password" minlength="8" required dir="ltr"></label>
          <label class="field mt"><span>${esc(t("password_again"))}</span>
            <input type="password" id="pw2" autocomplete="new-password" minlength="8" required dir="ltr"></label>
          <p class="err" id="setup-err" hidden></p>
          <button class="btn primary mt" type="submit">${esc(t("create"))}</button>
        </form>
      </div>`;
    document.getElementById("setup-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const pw = document.getElementById("pw").value;
      const pw2 = document.getElementById("pw2").value;
      const err = document.getElementById("setup-err");
      err.hidden = true;
      if (pw !== pw2) { err.textContent = "…"; err.hidden = false; return; }
      try {
        const r = await api("POST", "/api/setup", { password: pw, language: S.lang });
        S.csrf = r.csrf || "";
        await renderApp();
      } catch (e) {
        err.textContent = e.message;
        err.hidden = false;
      }
    });
  }

  function renderLogin() {
    $app.innerHTML = `
      <div class="auth">
        <form class="card" id="login-form">
          <div class="brand"><span class="logo">${GHOST_SVG}</span><span>Ghost7X</span></div>
          <h1>${esc(t("login_title"))}</h1>
          <p class="hint">${esc(t("tagline"))}</p>
          <label class="field mt"><span>${esc(t("password"))}</span>
            <input type="password" id="pw" autocomplete="current-password" required dir="ltr"></label>
          <p class="err" id="login-err" hidden></p>
          <button class="btn primary mt" type="submit">${esc(t("login"))}</button>
        </form>
      </div>`;
    document.getElementById("login-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const err = document.getElementById("login-err");
      err.hidden = true;
      try {
        const r = await api("POST", "/api/login", { password: document.getElementById("pw").value });
        S.csrf = r.csrf || "";
        await renderApp();
      } catch (e) {
        err.textContent = e.message;
        err.hidden = false;
      }
    });
  }

  // ---- shell ------------------------------------------------------------

  async function doLogout() {
    try { await api("POST", "/api/logout", {}); } catch { /* ignore */ }
    S.csrf = "";
    if (S.es) { S.es.close(); S.es = null; }
    renderLogin();
  }

  function appearancePopover() {
    const dots = ACCENTS.map((a) => `<button type="button" data-accent-opt="${a.id}" style="--c:${a.c}" aria-label="${a.id}" aria-pressed="false"></button>`).join("");
    return `<h4>${esc(t("theme"))}</h4>
      <div class="seg">
        <button type="button" data-theme-opt="dark">${esc(t("theme_night"))}</button>
        <button type="button" data-theme-opt="light">${esc(t("theme_dawn"))}</button>
      </div>
      <h4>${esc(t("accent"))}</h4>
      <div class="dots">${dots}</div>
      <h4>${esc(t("preset"))}</h4>
      <button type="button" class="btn small preset-btn" data-preset="backpack">${esc(t("preset_backpack"))}</button>`;
  }

  async function renderApp() {
    $app.innerHTML = `
      <div class="app-shell">
        <div class="main-col">
          <header class="topbar">
            <div class="brand"><span class="logo">${GHOST_SVG}</span><span>Ghost7X<br><small><span id="ver"></span> · <span id="srv-meta"></span></small></span></div>
            <div class="top-actions">
              <button class="icon-btn" id="bell-btn" type="button" aria-label="${esc(t("events"))}">${icon("bell")}<span class="bell-badge" id="bell-badge" hidden></span></button>
              <button class="icon-btn" id="theme-btn" type="button" aria-label="${esc(t("appearance"))}">${icon("theme")}</button>
              <button class="icon-btn" id="logout-top" type="button" aria-label="${esc(t("logout"))}">${icon("logout")}</button>
            </div>
          </header>
          <section class="server-strip" id="server-strip" hidden></section>
          <nav class="nav pill-tabs" id="nav">
            <button data-view="overview">${icon("dashboard")}<span>${esc(t("nav_overview"))}</span></button>
            <button data-view="test">${icon("speedtest")}<span>${esc(t("nav_test"))}</span></button>
            <button data-view="tunnels">${icon("tunnels")}<span>${esc(t("nav_tunnels"))}</span></button>
            <button data-view="terminal">${icon("logs")}<span>${esc(t("nav_terminal"))}</span></button>
            <button data-view="manage">${icon("settings")}<span>${esc(t("nav_manage"))}</span></button>
          </nav>
          <main id="main" class="shell"></main>
        </div>
      </div>
      <div id="modal-root"></div>
      <div class="appear" id="appear" hidden></div>`;
    document.getElementById("nav").addEventListener("click", (ev) => {
      const b = ev.target.closest("button[data-view]");
      if (!b) return;
      S.view = b.dataset.view;
      paint();
    });
    document.getElementById("logout-top").addEventListener("click", () => doLogout());
    document.getElementById("bell-btn").addEventListener("click", () => { S.view = "terminal"; paint(); });
    const appear = document.getElementById("appear");
    appear.innerHTML = appearancePopover();
    bindAppearance(appear);
    const themeBtn = document.getElementById("theme-btn");
    themeBtn.addEventListener("click", (ev) => {
      ev.stopPropagation();
      const r = themeBtn.getBoundingClientRect();
      appear.style.top = Math.min(window.innerHeight - 200, r.bottom + 8) + "px";
      appear.style.left = Math.max(8, r.right - 236) + "px";
      const opening = appear.hidden || !appear.classList.contains("on");
      appear.hidden = false;
      requestAnimationFrame(() => appear.classList.toggle("on", opening));
    });
    if (!S.appearWired) {
      S.appearWired = true;
      document.addEventListener("click", (ev) => {
        const ap = document.getElementById("appear");
        if (!ap || !ap.classList.contains("on")) return;
        if (ev.target.closest("#appear, #theme-btn")) return;
        ap.classList.remove("on");
      });
    }
    if (!$app._gotoWired) {
      $app._gotoWired = true;
      const go = (el) => { S.view = el.dataset.goto; paint(); };
      $app.addEventListener("click", (ev) => {
        const g = ev.target.closest("[data-goto]");
        if (g) go(g);
      });
      $app.addEventListener("keydown", (ev) => {
        if (ev.key !== "Enter" && ev.key !== " ") return;
        const g = ev.target.closest("[data-goto]");
        if (!g) return;
        ev.preventDefault();
        go(g);
      });
    }
    await refresh();
    startStream();
    installPalette();
    positionTour();
  }

  function startStream() {
    if (S.es || !window.EventSource) return;
    const es = new EventSource("/api/stream");
    S.es = es;
    es.addEventListener("state", (ev) => {
      try { ingestState(JSON.parse(ev.data)); paint(); } catch { /* ignore */ }
    });
    es.addEventListener("error", () => {
      if (es.readyState === EventSource.CLOSED) {
        S.es = null;
        setTimeout(startStream, 3000);
      }
    });
  }

  async function refresh() {
    try {
      ingestState(await api("GET", "/api/state"));
    } catch (e) {
      if (e.status === 401) return renderLogin();
      toast(e.message, "error");
      return;
    }
    paint();
  }

  // The SERVER strip shows the panel's host: the online exit server
  // when there is one, else the first online server, else the first server.
  function pickHostServer(servers) {
    const list = servers || [];
    return list.find((s) => s.online && s.role === "exit")
      || list.find((s) => s.online)
      || list[0] || null;
  }

  // Throughput now, from the usage series: the last bucket's bytes divided
  // by the bucket interval measured from the timestamps themselves
  // (per-minute buckets; "—" when the interval cannot be measured).
  function throughputNow(usage) {
    const series = (usage && usage.series) || [];
    if (series.length < 2) return "—";
    const last = series[series.length - 1], prev = series[series.length - 2];
    const dt = (new Date(last.at).getTime() - new Date(prev.at).getTime()) / 1000;
    if (!dt || dt <= 0) return "—";
    const mbps = (((Number(last.tx) || 0) + (Number(last.rx) || 0)) / dt) * 8 / 1e6;
    return (mbps >= 10 ? mbps.toFixed(0) : mbps.toFixed(1)) + " Mbps";
  }

  // BackPack SERVER strip: the host server's Processor / Memory / Download /
  // Upload as four stat cards. Disk and Swap are NOT exposed by the API
  // (model.Server has no disk/swap fields), so they stay out until a Go
  // change adds them. Lives outside #main, so it updates on every paint
  // even while the user is typing in a form.
  // BackPack SERVER strip: six stat cards in BackPack's exact order —
  // Processor, Memory, Disk, Swap, Download, Upload — for the panel's
  // host server (the online exit server, else the first online server).
  // Disk/Swap/memory totals come from the agent's host stats (Go 0.3.6);
  // until an agent reports them the card shows "—" / "not configured".
  // Download/Upload show the live rate from the last usage bucket, the
  // vertical bars of the last 22 readings and the peak, like BackPack.
  function paintServerStrip() {
    const strip = document.getElementById("server-strip");
    if (!strip || !S.state) return;
    const st = S.state;
    const servers = st.servers || [];
    const host = pickHostServer(servers);
    if (!host) { strip.hidden = true; strip.innerHTML = ""; return; }
    strip.hidden = false;
    const usage = st.usage || {};
    const series = usage.series || [];
    const rxVals = series.map((p) => Number(p.rx) || 0);
    const txVals = series.map((p) => Number(p.tx) || 0);
    const cpu = Math.round(host.cpu_pct || 0), ram = Math.round(host.ram_pct || 0);
    const memTotalMB = Number(host.mem_total_mb) || 0;
    const memUsedGiB = memTotalMB ? (ram / 100) * memTotalMB / 1024 : 0;
    const memTotalGiB = memTotalMB / 1024;
    const diskPct = host.disk_pct, diskTotalGB = Number(host.disk_total_gb) || 0;
    const diskUsedGB = diskTotalGB && diskPct != null ? (diskPct / 100) * diskTotalGB : 0;
    const swapPct = host.swap_pct, swapTotalMB = Number(host.swap_total_mb) || 0;
    const swapUsedMB = swapTotalMB && swapPct != null ? (swapPct / 100) * swapTotalMB : 0;
    // Per-minute buckets: rate (Kb/s) of each of the last 22 readings.
    const bucketDt = (() => {
      if (series.length < 2) return 60;
      const dt = (new Date(series[series.length - 1].at).getTime() - new Date(series[series.length - 2].at).getTime()) / 1000;
      return dt > 0 ? dt : 60;
    })();
    const rates = (vals) => vals.slice(-22).map((v) => (v / bucketDt) * 8 / 1000);
    const rxRates = rates(rxVals), txRates = rates(txVals);
    const rxNow = rxRates.length ? rxRates[rxRates.length - 1] : 0;
    const txNow = txRates.length ? txRates[txRates.length - 1] : 0;
    const rxPeak = rxRates.length ? Math.max(...rxRates) : 0;
    const txPeak = txRates.length ? Math.max(...txRates) : 0;
    const fmtKb = (v) => v >= 1000 ? `${(v / 1000).toFixed(1)} Mb/s` : `${Math.round(v)} Kb/s`;
    const gib = (v) => `${v.toFixed(1)} GiB`;
    strip.innerHTML = `
      <div class="strip-head"><h2>${esc(t("server_strip"))}</h2><span class="hint" dir="ltr">${esc(host.name)} · ${esc(host.address)} · ${esc(host.version || "")}</span></div>
      <div class="srv-grid">
        <div class="card srv-stat">
          <div class="hs-top"><span class="hs-num num">${cpu}<small>%</small></span><span class="hs-label">${esc(t("cpu"))}</span></div>
          <div class="dashline"></div>
          <div class="hs-sub">${host.load1 != null ? `${esc(t("load"))} ${Number(host.load1).toFixed(2)}` : `${esc(t("up_for"))} ${uptimeStr(host.uptime_sec || 0)}`}</div>
        </div>
        <div class="card srv-stat">
          <div class="hs-top"><span class="hs-num num">${ram}<small>%</small></span><span class="hs-label">${esc(t("ram"))}</span></div>
          ${segBar(ram, 24, ram >= 85 ? "over" : ram >= 60 ? "hot" : "")}
          <div class="hs-sub">${memTotalMB ? `${gib(memUsedGiB)} / ${gib(memTotalGiB)}` : (host.uptime_sec ? `${esc(t("up_for"))} ${uptimeStr(host.uptime_sec)}` : "—")}</div>
        </div>
        <div class="card srv-stat">
          <div class="hs-top"><span class="hs-num num">${diskPct != null ? Math.round(diskPct) + "<small>%</small>" : "—"}</span><span class="hs-label">${esc(t("disk"))}</span></div>
          ${diskPct != null ? segBar(diskPct, 24, diskPct >= 85 ? "over" : diskPct >= 60 ? "hot" : "") : `<div class="dashline"></div>`}
          <div class="hs-sub">${diskTotalGB ? `${gib(diskUsedGB)} / ${gib(diskTotalGB)}` : "—"}</div>
        </div>
        <div class="card srv-stat">
          <div class="hs-top"><span class="hs-num num">${swapTotalMB ? Math.round(swapPct || 0) + "<small>%</small>" : "0<small>%</small>"}</span><span class="hs-label">${esc(t("swap"))}</span></div>
          ${swapTotalMB ? segBar(swapPct || 0, 24, (swapPct || 0) >= 85 ? "over" : (swapPct || 0) >= 60 ? "hot" : "") : `<div class="dashline"></div>`}
          <div class="hs-sub">${swapTotalMB ? `${Math.round(swapUsedMB)} / ${Math.round(swapTotalMB)} MB` : esc(t("not_configured"))}</div>
        </div>
        <div class="card srv-stat">
          <div class="hs-top"><span class="hs-num num" dir="ltr">${fmtKb(rxNow)}</span><span class="hs-label">${esc(t("download"))}</span></div>
          ${rxVals.length ? `<div class="vbars-wrap">${vbars(rxVals)}</div>` : ""}
          <div class="hs-sub">${esc(t("best"))} ${fmtKb(rxPeak)} ${esc(t("last_22"))}</div>
        </div>
        <div class="card srv-stat">
          <div class="hs-top"><span class="hs-num num" dir="ltr">${fmtKb(txNow)}</span><span class="hs-label">${esc(t("upload"))}</span></div>
          ${txVals.length ? `<div class="vbars-wrap">${vbars(txVals)}</div>` : ""}
          <div class="hs-sub">${esc(t("best"))} ${fmtKb(txPeak)} ${esc(t("last_22"))}</div>
        </div>
      </div>`;
  }

  function countProblems() {
    const st = S.state;
    if (!st) return 0;
    let n = 0;
    (st.tunnels || []).forEach((x) => {
      if ((x.problems || []).length) n += x.problems.length;
      else if (x.status && x.status.state === "down") n += 1;
    });
    (st.servers || []).forEach((s) => { if (!s.online) n += 1; });
    return n;
  }

  function paintHealth() {
    const st = S.state;
    if (!st) return;
    const servers = st.servers || [];
    const problems = countProblems();
    const meta = document.getElementById("srv-meta");
    if (meta) {
      const host = pickHostServer(servers);
      meta.textContent = host ? `${host.name} · ${host.address}` : "";
    }
    const bell = document.getElementById("bell-badge");
    if (bell) {
      bell.hidden = !problems;
      bell.textContent = problems ? String(problems) : "";
    }
  }

  function paint() {
    if (!S.state) return;
    const main = document.getElementById("main");
    if (!main) return;
    document.querySelectorAll("#nav button").forEach((b) => {
      b.classList.toggle("active", b.dataset.view === S.view);
    });
    const info = S.state.info || {};
    const ver = document.getElementById("ver");
    if (ver) ver.textContent = "v" + (info.version || "?");
    paintHealth();
    paintServerStrip();
    // Never rebuild the view while the user is typing in a form field: an
    // SSE state push would destroy the focused input and eat the keystrokes
    // (upstream fix 8125b7b). The next paint after blur redraws the view.
    const ae = document.activeElement;
    if (ae && main.contains(ae) && /^(INPUT|SELECT|TEXTAREA)$/.test(ae.tagName)) return;
    if (S.view === "overview") viewOverview(main);
    else if (S.view === "tunnels") viewTunnels(main);
    else if (S.view === "test") viewSpeedtest(main);
    else if (S.view === "terminal") viewLogs(main);
    else viewManage(main);
  }

  function serverName(id) {
    const s = (S.state.servers || []).find((x) => x.id === id);
    return s ? s.name : id;
  }

  function badge(state) {
    const cls = state === "up" ? "up" : state === "down" ? "down" : state === "connecting" || state === "degraded" ? "connecting" : "off";
    return `<span class="badge ${cls}">${esc(t("st_" + state) || state)}</span>`;
  }

  function sparkline(series) {
    const pts = (series || []).map((p) => (Number(p.tx) || 0) + (Number(p.rx) || 0));
    if (!pts.length) return `<p class="hint">${esc(t("no_events"))}</p>`;
    const w = 600, h = 64, max = Math.max(...pts, 1);
    const step = pts.length > 1 ? w / (pts.length - 1) : w;
    const path = pts.map((v, i) => `${i === 0 ? "M" : "L"}${(i * step).toFixed(1)},${(h - (v / max) * (h - 6) - 3).toFixed(1)}`).join(" ");
    return `<svg class="spark" viewBox="0 0 ${w} ${h}" preserveAspectRatio="none" role="img" aria-label="${esc(t("traffic_24h"))}">
      <path d="${path}" fill="none" stroke="#4cc38a" stroke-width="2" stroke-linejoin="round"></path>
    </svg>`;
  }

  // BackPack-style segmented bar: filled segments in light grey/white,
  // the rest dim. cls "hot"/"over" colours the filled part.
  function segBar(pct, n, cls) {
    const segs = n || 24;
    const on = Math.round(Math.max(0, Math.min(100, pct)) / 100 * segs);
    let out = "";
    for (let i = 0; i < segs; i++) out += `<i class="${i < on ? "on " + (cls || "") : ""}"></i>`;
    return `<div class="segbar" role="img" aria-label="${Math.round(pct)}%">${out}</div>`;
  }

  // Vertical traffic bars (BackPack download/upload cards): one bar per
  // usage bucket, the tallest highlighted.
  function vbars(values) {
    const vals = (values || []).slice(-22);
    if (!vals.length) return "";
    const max = Math.max(...vals, 1);
    return `<div class="vbars">${vals.map((v) => `<i class="${v >= max * 0.999 ? "hot" : ""}" style="height:${Math.max(4, Math.round((v / max) * 100))}%"></i>`).join("")}</div>`;
  }

  // Green RTT sparkline for a tunnel card, drawn from the client-side ring
  // buffer (see ingestState). A single reading draws flat; no history at
  // all draws the BackPack "no ping" flat line at the bottom.
  function rttSparkline(id, rtt, state) {
    const hist = (rttHist[id] || []).slice();
    if (!hist.length && !rtt) {
      return `<div class="rtt-spark flat"><svg class="rtt-spark-svg" viewBox="0 0 220 64" preserveAspectRatio="none" role="img" aria-label="${esc(t("no_ping"))}"><path d="M0,58 L220,58" fill="none" stroke="#565c63" stroke-width="2"/></svg></div>`;
    }
    const pts = hist.length ? hist : [rtt];
    if (pts.length === 1) pts.push(pts[0]);
    const w = 220, h = 64;
    const min = Math.min(...pts), max = Math.max(...pts);
    const span = Math.max(max - min, 1);
    const step = w / (pts.length - 1);
    const coords = pts.map((v, i) => [i * step, h - 8 - ((v - min) / span) * (h - 18)]);
    const line = coords.map(([x, y], i) => `${i ? "L" : "M"}${x.toFixed(1)},${y.toFixed(1)}`).join(" ");
    const area = `${line} L${w},${h} L0,${h} Z`;
    const up = state === "up";
    const col = up ? "#4cc38a" : "#565c63";
    const fill = up ? "rgba(76,195,138,.13)" : "rgba(120,125,130,.10)";
    return `<div class="rtt-spark"><svg class="rtt-spark-svg" viewBox="0 0 ${w} ${h}" preserveAspectRatio="none" role="img" aria-label="${esc(t("rtt"))}">
      <path d="${area}" fill="${fill}" stroke="none"></path>
      <path d="${line}" fill="none" stroke="${col}" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"></path>
    </svg></div>`;
  }

  // Overview: BackPack's first tab — a plain summary and nothing else.
  // No map, no charts: counts, today's traffic and problems in plain
  // words. The tunnel list lives on the Tunnels tab, management on Manage.
  function viewOverview(main) {
    const st = S.state;
    const servers = st.servers || [];
    const tunnels = st.tunnels || [];
    const online = servers.filter((s) => s.online).length;
    const up = tunnels.filter((x) => x.status && x.status.state === "up").length;
    const usage = st.usage || {};
    const problems = countProblems();
    const probLines = [];
    tunnels.forEach((x) => {
      (x.problems || []).forEach((p) => probLines.push(`${x.name}: ${p}`));
      if (!(x.problems || []).length && x.status && x.status.state === "down") probLines.push(`${x.name}: ${t("st_down")}`);
    });
    servers.forEach((s) => { if (!s.online) probLines.push(`${s.name}: ${t("st_down")}`); });
    if (!servers.length) {
      main.innerHTML = `
        <div class="empty-map">
          <div class="ghost-float">${GHOST_SVG}</div>
          <h3>${esc(t("empty_servers_title"))}</h3>
          <p>${esc(t("empty_servers_lead"))}</p>
          <button class="btn primary" data-goto="manage">${esc(t("add_server"))}</button>
        </div>`;
      return;
    }
    main.innerHTML = `
      <section class="card">
        <h2>${esc(t("nav_overview"))}</h2>
        <p class="hint">${esc(t("ov_lead"))}</p>
        <div class="grid stats">
          <div class="card stat-card" data-goto="tunnels" role="button" tabindex="0">
            <div class="stat-top"><span class="stat-ico">${icon("tunnels")}</span><span class="label">${esc(t("tunnels_up"))}</span></div>
            <span class="value num">${up}<small> / ${tunnels.length}</small></span>
            <span class="sub">${esc(t("servers_total"))}: ${online}/${servers.length} ${esc(t("online"))}</span>
          </div>
          <div class="card stat-card" data-goto="tunnels" role="button" tabindex="0">
            <div class="stat-top"><span class="stat-ico">${icon("usage")}</span><span class="label">${esc(t("ov_traffic"))}</span></div>
            <span class="value num" dir="ltr">${bytes((Number(usage.today_tx) || 0) + (Number(usage.today_rx) || 0))}</span>
            <span class="sub" dir="ltr">↓ ${bytes(usage.today_rx)} · ↑ ${bytes(usage.today_tx)}</span>
          </div>
          <div class="card stat-card" data-goto="terminal" role="button" tabindex="0">
            <div class="stat-top"><span class="stat-ico">${icon("health")}</span><span class="label">${esc(t("problems"))}</span></div>
            <span class="value num">${problems}</span>
            <span class="sub">${problems ? esc(t("problems")) : esc(t("all_ok"))}</span>
          </div>
        </div>
        ${probLines.length ? `<h3 class="mt">${esc(t("problems"))}</h3><ul class="events">${probLines.map((p) => `<li><span>${esc(p)}</span></li>`).join("")}</ul>` : `<p class="hint mt">${esc(t("all_ok"))}</p>`}
        <div class="row-actions mt"><button class="btn" id="ov-diagnose">${esc(t("diagnose"))}</button>
        <button class="btn" data-goto="tunnels">${esc(t("view_all"))} · ${esc(t("tunnels"))}</button></div>
      </section>`;
    const dg = document.getElementById("ov-diagnose");
    if (dg) dg.addEventListener("click", async () => {
      try { await api("POST", "/api/health/diagnose", {}); toast(t("diagnose_started"), "ok"); setTimeout(refresh, 1500); }
      catch (e) { toast(e.message, "error"); }
    });
  }

  // Tunnel card, BackPack's exact layout: name + exit location, loss +
  // Online, transport/direction/profile badges + ports + Live dropdown,
  // big ms + green sparkline on a dotted grid, "X · up Y", "IP · port",
  // quota row ("X / ∞" + segbar + pencil), "↓ ↑" + four icon buttons.
  // Problems stay in plain words above the quota row.
  function tunnelCard(x) {
    const s = x.status || {};
    const state = s.state || "down";
    const cardCls = state === "up" ? "is-up" : state === "degraded" || state === "connecting" ? "is-degraded" : "is-down";
    const used = (Number(x.month_tx) || 0) + (Number(x.month_rx) || 0);
    const qgb = Number((x.options || {}).quota_gb) || 0;
    const qbytes = qgb * 1e9;
    const pct = qbytes > 0 ? Math.min(100, Math.round((used / qbytes) * 100)) : 0;
    const probs = (x.problems || []).length ? `<div class="err">${esc(x.problems.join(" · "))}</div>` : "";
    const down = s.down_reason ? `<div class="hint">${esc(t("down_reason"))}: ${esc(s.down_reason)}</div>` : "";
    const exitSrv = (S.state.servers || []).find((v) => v.id === x.exit) || {};
    const entrySrv = (S.state.servers || []).find((v) => v.id === x.entry) || {};
    const addr = entrySrv.public_ip || entrySrv.address || "";
    const upMin = s.since ? Math.max(0, Math.round((Date.now() - new Date(s.since).getTime()) / 60000)) : 0;
    const totalBytes = (Number(s.tx_bytes) || 0) + (Number(s.rx_bytes) || 0);
    const profile = (x.options || {}).profile || "";
    const badges = `<span class="tp-badge hot">${esc((s.active_transport || x.transport || "").toUpperCase())}</span>`
      + (x.direction === "reverse"
        ? `<span class="tp-badge">${esc(t("reverse").toUpperCase())}</span>`
        : `<span class="tp-badge">${esc(t("direct").toUpperCase())}</span>`)
      + (profile && profile !== "balanced" ? `<span class="tp-badge">${esc(profile.toUpperCase())}</span>` : "");
    const ports = (x.forwards || []).map((f) => f.listen_port).join(", ");
    const quotaLabel = qbytes > 0 ? `${bytes(used)} / ${bytes(qbytes)}` : `${bytes(used)} / ∞`;
    const firstPort = (x.forwards || [])[0] ? (x.forwards || [])[0].listen_port : "";
    const entryAddr = addr && firstPort ? `${addr}:${firstPort}` : addr;
    return `<article class="card item-card ${cardCls}">
      <div class="ic-head">
        <div class="ic-title"><span class="srv-glyph">${GHOST_SVG}</span><span>${esc(x.name)}</span>
          <span class="hint">${esc(serverName(x.exit))}${exitSrv.address ? ` · ${esc(exitSrv.address)}` : ""}</span>
        </div>
        <div class="ic-head-right">
          ${s.loss_pct != null ? `<span class="loss num" dir="ltr">${Number(s.loss_pct).toFixed(1)}%</span>` : ""}
          <span class="live-dot ${state === "up" ? "up" : "down"}"></span><span>${esc(state === "up" ? t("online") : (t("st_" + state) || state))}</span>
        </div>
      </div>
      <div class="bp-badges">${badges}${ports ? `<span class="bp-ports" dir="ltr">${esc(ports)}</span>` : ""}<select class="live-select ${x.enabled ? "live" : "paused"}" data-live="${esc(x.id)}" aria-label="${esc(t("live"))}"><option value="live"${x.enabled ? " selected" : ""}>${esc(t("live"))}</option><option value="paused"${x.enabled ? "" : " selected"}>${esc(t("paused"))}</option></select></div>
      <div class="bp-lat dots">
        <div class="bp-lat-num">
          <span class="num" dir="ltr">${s.rtt_ms ? Number(s.rtt_ms).toFixed(1) : "—"}<small>${s.rtt_ms ? " ms" : " " + esc(t("no_ping"))}</small></span>
          <span class="bp-sub" dir="ltr">${bytes(totalBytes)}${upMin ? " · " + esc(t("up_for")) + " " + upMin + "m" : ""}</span>
          <span class="bp-sub" dir="ltr">${esc(addr)}${addr && x.carrier_port ? " · " : ""}${x.carrier_port ? "port " + x.carrier_port : ""}</span>
        </div>
        ${rttSparkline(x.id, s.rtt_ms, state)}
      </div>
      ${probs}${down}
      <div class="quota-row">
        <span class="num" dir="ltr">${esc(quotaLabel)}</span>
        ${segBar(pct, 24, pct >= 100 ? "over" : pct >= 80 ? "hot" : "")}
        <button class="icon-btn" data-act="edit" data-id="${esc(x.id)}" title="${esc(t("edit_tunnel"))}" aria-label="${esc(t("edit_tunnel"))}">${icon("edit")}</button>
      </div>
      <div class="ic-foot">
        <span class="num" dir="ltr">↓ ${bytes(x.month_rx)} · ↑ ${bytes(x.month_tx)}</span>
        <span class="foot-btns">
          <button class="icon-btn" data-act="edit" data-id="${esc(x.id)}" title="${esc(t("edit_tunnel"))}" aria-label="${esc(t("edit_tunnel"))}">${icon("edit")}</button>
          <button class="icon-btn" data-act="copyaddr" data-id="${esc(x.id)}" data-addr="${esc(entryAddr)}" title="${esc(t("copy"))}" aria-label="${esc(t("copy"))}">${icon("copy")}</button>
          <button class="icon-btn" data-act="speed" data-id="${esc(x.id)}" title="${esc(t("speedtest"))}" aria-label="${esc(t("speedtest"))}">${icon("speedtest")}</button>
          <button class="icon-btn" data-act="menu" data-id="${esc(x.id)}" title="…" aria-label="…">…</button>
        </span>
      </div>
    </article>`;
  }

  function tunnelCards(tunnels) {
    if (!tunnels.length) return `<p class="hint">${esc(t("no_tunnels"))}</p>`;
    return `<div class="cards">${tunnels.map((x) => tunnelCard(x)).join("")}</div>`;
  }

  // "More" menu of a tunnel card: the actions that do not fit as icons,
  // as plain text buttons (toggle / restart / logs / delete).
  function showTunnelMenu(id) {
    const x = (S.state.tunnels || []).find((v) => v.id === id);
    if (!x) return;
    const close = modal(`<h2>${esc(x.name)}</h2>
      <div class="row-actions">
        <button class="btn" data-act="toggle" data-id="${esc(id)}">${esc(t("toggle"))}</button>
        <button class="btn" data-act="restart" data-id="${esc(id)}">${esc(t("restart"))}</button>
        <button class="btn" data-act="logs" data-id="${esc(id)}">${esc(t("logs"))}</button>
        <button class="btn danger" data-act="delete" data-id="${esc(id)}">${esc(t("remove"))}</button>
      </div>`);
    const root = document.getElementById("modal-root");
    wireTunnelActions(root);
    root.querySelectorAll("[data-act]").forEach((b) => b.addEventListener("click", () => close()));
  }

  function eventsList(evs) {
    if (!evs.length) return `<p class="hint">${esc(t("no_events"))}</p>`;
    return `<ul class="events">${evs.map((e) => `
      <li>
        <span class="when">${esc(when(e.at))}</span>
        <span class="${esc(e.level)}"> ${esc(e.message)}</span>
        ${e.detail ? `<br><span class="hint">${esc(e.detail)}</span>` : ""}
      </li>`).join("")}</ul>`;
  }

  function wireTunnelActions(root) {
    root.querySelectorAll("[data-live]").forEach((sel) => {
      sel.addEventListener("change", async () => {
        try {
          await api("POST", `/api/tunnels/${encodeURIComponent(sel.dataset.live)}/toggle`, { enabled: sel.value === "live" });
          await refresh();
        } catch (e) { toast(e.message, "error"); await refresh(); }
      });
    });
    root.querySelectorAll("[data-act]").forEach((b) => {
      b.addEventListener("click", async () => {
        const id = b.dataset.id;
        const act = b.dataset.act;
        try {
          if (act === "toggle") await api("POST", `/api/tunnels/${encodeURIComponent(id)}/toggle`, {});
          else if (act === "restart") await api("POST", `/api/tunnels/${encodeURIComponent(id)}/restart`, {});
          else if (act === "speed") {
            S.preset = id;
            S.view = "test";
            paint();
            return;
          } else if (act === "edit") {
            return openTunnelEdit(id);
          } else if (act === "copyaddr") {
            copyText(b.dataset.addr || "", b);
            return;
          } else if (act === "menu") {
            return showTunnelMenu(id);
          }
          else if (act === "logs") return showLogs(id);
          else if (act === "delete") {
            if (!confirm(t("confirm_delete"))) return;
            await api("DELETE", `/api/tunnels/${encodeURIComponent(id)}`);
          }
          await refresh();
        } catch (e) {
          toast(e.message, "error");
        }
      });
    });
  }


  // The panel's readJSON rejects unknown fields, and /api/state returns
  // tunnelView (Tunnel + status/sides/health/today_*/month_*/problems).
  // A PUT must therefore send ONLY model.Tunnel fields — the same
  // keepFields lesson as the 0.3.4 terminal menu. Sending the whole
  // state record (as the old rename did) was rejected by the panel.
  const TUNNEL_FIELDS = ["id", "name", "order", "entry", "exit", "transport", "fallbacks", "direction", "entry_listen", "carrier_port", "forwards", "options", "enabled", "smart_group", "created_at", "updated_at"];
  const FORWARD_FIELDS = ["listen_port", "protocol", "backends", "proxy_proto", "max_per_ip", "label"];
  const OPTION_FIELDS = ["encryption", "profile", "mimicry", "rotate_seconds", "time_key_seconds", "sealed_quic", "fec", "fec_data", "fec_parity", "duplicate", "duplicate_gap_ms", "adaptive_fec", "ws_path", "ws_host", "ws_user_agent", "early_data", "cdn", "tls_mode", "cert_file", "key_file", "sni", "decoy_root", "mss", "dscp", "spoof_source", "smart_path", "health_probe", "speedtest", "rate_limit_mbps", "quota_gb", "restart_every_minutes"];
  function pickFields(obj, fields) {
    const out = {};
    (fields || []).forEach((f) => { if (obj && obj[f] !== undefined) out[f] = obj[f]; });
    return out;
  }
  function tunnelPutBody(cur, patch) {
    const base = pickFields(cur, TUNNEL_FIELDS);
    base.forwards = (cur.forwards || []).map((f) => pickFields(f, FORWARD_FIELDS));
    base.options = pickFields(cur.options || {}, OPTION_FIELDS);
    const out = { ...base, ...(patch || {}) };
    if (patch && patch.forwards !== undefined) out.forwards = patch.forwards;
    if (patch && patch.options !== undefined) out.options = { ...base.options, ...patch.options };
    return out;
  }

  // BackPack-style edit dialog, in BackPack's order: header + intro line,
  // Accept UDP, performance preset, MSS, FEC, Bandwidth | Quota, the
  // forwarded ports, then a folded "More options". Only fields the PUT
  // endpoint accepts are shown: no Auto MTU, no Stealth switch and no Max
  // connections (the API has no such fields). Accept UDP is real: it
  // rewrites every forward's protocol on save (on -> "both", off ->
  // "tcp"). Entry/exit stay fixed here — moving a tunnel means deleting
  // and recreating it.
  function openTunnelEdit(id) {
    const cur = (S.state.tunnels || []).find((x) => x.id === id);
    if (!cur) return;
    const o = cur.options || {};
    const opt = (v, label) => `<option value="${v}"${(o.profile || "") === v ? " selected" : ""}>${label}</option>`;
    const num = (v) => (v === undefined || v === null ? "" : String(v));
    const entrySrv = (S.state.servers || []).find((v) => v.id === cur.entry) || {};
    const entryAddr = entrySrv.public_ip || entrySrv.address || "";
    const udpOn = (cur.forwards || []).some((f) => f.protocol === "both" || f.protocol === "udp");
    const close = modal(`<div class="te-head">
      <div><h2>${esc(cur.name)}</h2><p class="hint">${esc(cur.transport)} · ${esc(cur.direction)}${entryAddr ? ` · ${esc(entryAddr)}` : ""}${cur.carrier_port ? `:${cur.carrier_port}` : ""}</p></div>
      <button class="btn small" type="button" id="te-history">${esc(t("history"))}</button>
    </div>
    <p class="hint">${esc(t("edit_intro"))}</p>
      <form id="te-form">
        <label class="trow"><span>${esc(t("accept_udp"))}<small>${esc(t("accept_udp_hint"))}</small></span><input type="checkbox" id="te-udp"${udpOn ? " checked" : ""}></label>
        <label class="field"><span>${esc(t("profile"))}</span>
          <select id="te-profile">
            ${opt("balanced", t("profile_balanced"))}
            ${opt("ultraspeed", t("profile_ultraspeed"))}
            ${opt("gaming", t("profile_gaming"))}
          </select></label>
        <p class="hint" id="te-profile-hint"></p>
        <p class="err" id="te-profile-warn" hidden></p>
        <label class="field"><span>${esc(t("mss"))}</span><input id="te-mss" type="number" min="0" dir="ltr" value="${num(o.mss)}"></label>
        <p class="hint">${esc(t("mss_hint"))}</p>
        <label class="trow"><span>${esc(t("fec"))}<small>${esc(t("fec_hint"))}</small></span><input type="checkbox" id="te-fec"${o.fec ? " checked" : ""}></label>
        <label class="trow"><span>${esc(t("adaptive_fec"))}</span><input type="checkbox" id="te-afec"${o.adaptive_fec ? " checked" : ""}></label>
        <div class="row">
          <label class="field"><span>${esc(t("rate_mbps"))}</span><input id="te-rate" type="number" min="0" step="0.1" dir="ltr" value="${num(o.rate_limit_mbps)}"></label>
          <label class="field"><span>${esc(t("quota_gb"))}</span><input id="te-quota" type="number" min="0" step="0.1" dir="ltr" value="${num(o.quota_gb)}"></label>
        </div>
        <p class="hint">${esc(t("no_limit"))}</p>
        <h3>${esc(t("forwards"))}</h3>
        <p class="hint">${esc(t("udp_note"))}</p>
        <div id="te-fw-list"></div>
        <button type="button" class="btn small" id="te-fw-add">${esc(t("add_forward"))}</button>
        <details class="more-opt"><summary>${esc(t("more_options"))}</summary>
          <div class="row">
            <label class="field"><span>${esc(t("name"))}</span><input id="te-name" maxlength="48" value="${esc(cur.name)}" required></label>
            <label class="field"><span>${esc(t("transport"))}</span><select id="te-transport">${TRANSPORTS.map((x) => `<option value="${x}"${x === cur.transport ? " selected" : ""}>${x}</option>`).join("")}</select></label>
            <label class="field"><span>${esc(t("direction"))}</span><select id="te-direction"><option value="direct"${cur.direction !== "reverse" ? " selected" : ""}>${esc(t("direct"))}</option><option value="reverse"${cur.direction === "reverse" ? " selected" : ""}>${esc(t("reverse"))}</option></select></label>
            <label class="field"><span>${esc(t("carrier_port"))}</span><input id="te-port" type="number" min="0" max="65535" dir="ltr" value="${num(cur.carrier_port)}"></label>
            <label class="field"><span>${esc(t("smart_group") || "Smart group")}</span><input id="te-group" dir="ltr" value="${esc(cur.smart_group || "")}"></label>
          </div>
          <p class="hint" id="te-transport-hint" hidden></p>
          <div class="row">
            <label class="field"><span>${esc(t("duplicate"))} (0–3)</span><input id="te-dup" type="number" min="0" max="3" dir="ltr" value="${num(o.duplicate)}"></label>
            <label class="field"><span>${esc(t("restart_every"))}</span><input id="te-restart" type="number" min="0" dir="ltr" value="${num(o.restart_every_minutes)}"></label>
            <label class="field"><span>${esc(t("mimicry"))}</span><select id="te-mimicry">${["none", "chrome", "instagram", "whatsapp"].map((x) => `<option value="${x}"${(o.mimicry || "none") === x ? " selected" : ""}>${x}</option>`).join("")}</select></label>
            <label class="field"><span>${esc(t("rotate_seconds"))}</span><input id="te-rotate" type="number" min="0" dir="ltr" value="${num(o.rotate_seconds)}"></label>
            <label class="field"><span>${esc(t("time_key_seconds"))}</span><input id="te-timekey" type="number" min="0" dir="ltr" value="${num(o.time_key_seconds)}"></label>
            <label class="field"><span>${esc(t("tls_mode"))}</span><select id="te-tls">${["self-signed", "letsencrypt", "own"].map((x) => `<option value="${x}"${(o.tls_mode || "self-signed") === x ? " selected" : ""}>${x}</option>`).join("")}</select></label>
            <label class="field"><span>${esc(t("ws_path"))}</span><input id="te-wspath" dir="ltr" value="${esc(o.ws_path || "")}"></label>
            <label class="field"><span>${esc(t("ws_host"))}</span><input id="te-wshost" dir="ltr" value="${esc(o.ws_host || "")}"></label>
            <label class="field"><span>${esc(t("fallbacks") || "Fallbacks")}</span><input id="te-fallbacks" dir="ltr" placeholder="wss-mux, quic" value="${esc((cur.fallbacks || []).join(", "))}"></label>
          </div>
          <label class="trow"><span>${esc(t("smart_path"))}<small>${esc(t("smart_path_hint"))}</small></span><input type="checkbox" id="te-smart"${o.smart_path ? " checked" : ""}></label>
          <label class="trow"><span>${esc(t("sealed_quic"))}</span><input type="checkbox" id="te-sealed"${o.sealed_quic ? " checked" : ""}></label>
          <label class="trow"><span>${esc(t("health_probe"))}</span><input type="checkbox" id="te-probe"${o.health_probe ? " checked" : ""}></label>
          <label class="trow"><span>${esc(t("speedtest"))}</span><input type="checkbox" id="te-speed"${o.speedtest ? " checked" : ""}></label>
        </details>
        <p class="err" id="te-err" hidden></p>
        <pre id="te-pre" hidden></pre>
        <div class="row-actions mt">
          <span class="hint" id="te-status">${esc(t("nothing_changed"))}</span>
          <button class="btn" type="button" id="te-check">${esc(t("preflight"))}</button>
          <button class="btn" type="button" id="te-cancel">${esc(t("cancel"))}</button>
          <button class="btn primary" type="submit">${esc(t("save_changes"))}</button>
        </div>
      </form>`, true);
    const form = document.getElementById("te-form");
    const fwList = document.getElementById("te-fw-list");
    const addRow = (port, proto, backends) => {
      const div = document.createElement("div");
      div.className = "fw";
      div.innerHTML = `
        <input class="fw-port" type="number" min="1" max="65535" placeholder="${esc(t("listen_port"))}" value="${port || ""}" dir="ltr">
        <select class="fw-proto">
          <option value="tcp">tcp</option><option value="udp">udp</option><option value="both">both</option>
        </select>
        <input class="fw-back" placeholder="127.0.0.1:80" value="${esc(backends || "")}" dir="ltr">
        <button type="button" class="btn small danger" aria-label="${esc(t("remove"))}">×</button>`;
      div.querySelector("select").value = proto || "tcp";
      div.querySelector("button").addEventListener("click", () => div.remove());
      fwList.appendChild(div);
    };
    (cur.forwards || []).forEach((f) => addRow(f.listen_port, f.protocol, (f.backends || []).join(", ")));
    if (!cur.forwards || !cur.forwards.length) addRow("443", "both", "127.0.0.1:443");
    document.getElementById("te-fw-add").addEventListener("click", () => addRow("", "tcp", ""));
    document.getElementById("te-history").addEventListener("click", () => showLogs(id));
    document.getElementById("te-cancel").addEventListener("click", () => close());
    const dirty = () => { const s = document.getElementById("te-status"); if (s) s.textContent = t("changes_pending"); };
    form.addEventListener("input", dirty);
    form.addEventListener("change", dirty);
    const tsel = document.getElementById("te-transport");
    const tdir = document.getElementById("te-direction");
    const thint = document.getElementById("te-transport-hint");
    // Validate() checks DSCP/duplicate on the RAW options, not the profile
    // table (0.3.5): a profile's DSCP/duplicate apply where the transport
    // allows them and are ignored where they cannot, so Gaming and Ultra
    // speed save on every transport. Only an EXPLICIT duplicate on a TCP
    // carrier is still rejected — warn about that one only. UDP set from IsUDP().
    const UDP_TRANSPORTS = ["auto", "quic", "kcp", "udp-kcp-fec", "udp"];
    const syncProfileWarn = () => {
      const pwarn = document.getElementById("te-profile-warn");
      if (!pwarn) return;
      const udp = UDP_TRANSPORTS.includes(document.getElementById("te-transport").value);
      const dup = Number(document.getElementById("te-dup").value) || 0;
      let msg = "";
      if (dup > 0 && !udp) msg = t("profile_warn_dup");
      pwarn.textContent = msg;
      pwarn.hidden = !msg;
    };
    const syncTransport = () => {
      const tr = tsel.value;
      const directOnly = DIRECT_ONLY_TRANSPORTS.includes(tr);
      const reverseOpt = tdir.querySelector('option[value="reverse"]');
      reverseOpt.disabled = directOnly;
      if (directOnly && tdir.value === "reverse") tdir.value = "direct";
      const msgs = [];
      if (RAW_TRANSPORTS.includes(tr)) msgs.push(t("raw_carrier"));
      if (directOnly) msgs.push(t("direct_only"));
      thint.textContent = msgs.join(" · ");
      thint.hidden = msgs.length === 0;
      syncProfileWarn();
    };
    tsel.addEventListener("change", syncTransport);
    tdir.addEventListener("change", syncTransport);
    syncTransport();
    const psel = document.getElementById("te-profile");
    const phint = document.getElementById("te-profile-hint");
    const syncProfile = () => {
      phint.textContent = t("profile_hint_" + psel.value) || "";
      syncProfileWarn();
    };
    psel.addEventListener("change", syncProfile);
    document.getElementById("te-dup").addEventListener("change", syncProfileWarn);
    syncProfile();
    const readDraft = () => {
      let forwards = [...fwList.querySelectorAll(".fw")].map((d) => ({
        listen_port: Number(d.querySelector(".fw-port").value) || 0,
        protocol: d.querySelector(".fw-proto").value,
        backends: d.querySelector(".fw-back").value.split(",").map((x) => x.trim()).filter(Boolean),
      })).filter((f) => f.listen_port > 0);
      // Accept UDP is a tunnel-level switch: when it changed, rewrite
      // every forward's protocol (on -> "both", off -> "tcp").
      const udpNow = document.getElementById("te-udp").checked;
      if (udpNow !== udpOn) forwards = forwards.map((f) => ({ ...f, protocol: udpNow ? "both" : "tcp" }));
      return tunnelPutBody(cur, {
        name: document.getElementById("te-name").value.trim(),
        transport: tsel.value,
        direction: tdir.value,
        carrier_port: Number(document.getElementById("te-port").value) || 0,
        smart_group: document.getElementById("te-group").value.trim(),
        fallbacks: document.getElementById("te-fallbacks").value.split(",").map((x) => x.trim()).filter((x) => TRANSPORTS.includes(x)),
        forwards,
        options: {
          profile: psel.value,
          fec: document.getElementById("te-fec").checked,
          adaptive_fec: document.getElementById("te-afec").checked,
          smart_path: document.getElementById("te-smart").checked,
          duplicate: Number(document.getElementById("te-dup").value) || 0,
          rate_limit_mbps: Number(document.getElementById("te-rate").value) || 0,
          quota_gb: Number(document.getElementById("te-quota").value) || 0,
          restart_every_minutes: Number(document.getElementById("te-restart").value) || 0,
          mss: Number(document.getElementById("te-mss").value) || 0,
          mimicry: document.getElementById("te-mimicry").value,
          rotate_seconds: Number(document.getElementById("te-rotate").value) || 0,
          time_key_seconds: Number(document.getElementById("te-timekey").value) || 0,
          sealed_quic: document.getElementById("te-sealed").checked,
          ws_path: document.getElementById("te-wspath").value.trim(),
          ws_host: document.getElementById("te-wshost").value.trim(),
          tls_mode: document.getElementById("te-tls").value,
          health_probe: document.getElementById("te-probe").checked,
          speedtest: document.getElementById("te-speed").checked,
        },
      });
    };
    document.getElementById("te-check").addEventListener("click", async () => {
      // Preflight results render INSIDE the edit dialog (te-pre). The old
      // code opened a second modal() here, which replaced modal-root and
      // destroyed the edit form (and the draft) underneath.
      const out = document.getElementById("te-pre");
      const err = document.getElementById("te-err");
      err.hidden = true;
      try {
        const r = await api("POST", "/api/tunnels/preflight", readDraft());
        const checks = (r && (r.checks || r)) || [];
        const lines = (Array.isArray(checks) ? checks : []).map((c) =>
          `${c.ok ? "✓" : "✗"} ${c.name || ""}: ${c.detail || ""}`);
        out.textContent = lines.join("\n") || JSON.stringify(r, null, 2);
        out.hidden = false;
      } catch (e) {
        out.hidden = true;
        err.textContent = e.message;
        err.hidden = false;
      }
    });
    form.addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const err = document.getElementById("te-err");
      err.hidden = true;
      try {
        await api("PUT", `/api/tunnels/${encodeURIComponent(id)}`, readDraft());
        toast(t("edit_saved"), "ok");
        close();
        await refresh();
      } catch (e) {
        const probs = (e.data && e.data.problems) || [];
        err.textContent = probs.length ? probs.join(" · ") : e.message;
        err.hidden = false;
      }
    });
  }

  async function showLogs(id) {
    let lines = [];
    try { lines = await api("GET", `/api/tunnels/${encodeURIComponent(id)}/logs`); } catch (e) { toast(e.message, "error"); return; }
    const text = (lines || []).map((l) => `[${when(l.at)}] ${l.level || "info"} ${l.msg || l.message || ""}`).join("\n") || t("no_events");
    modal(`<h2>${esc(t("logs"))}</h2><pre>${esc(text)}</pre>`);
  }

  function modal(html, wide) {
    const root = document.getElementById("modal-root");
    root.innerHTML = `<div class="modal-backdrop"><div class="card modal${wide ? " wide" : ""}">${html}
      <div class="modal-foot"><button class="btn" id="modal-close">${esc(t("close"))}</button></div></div></div>`;
    const close = () => { root.innerHTML = ""; };
    document.getElementById("modal-close").addEventListener("click", close);
    root.querySelector(".modal-backdrop").addEventListener("click", (ev) => {
      if (ev.target === ev.currentTarget) close();
    });
    return close;
  }

  // ---- usage ------------------------------------------------------------

  function viewUsage(main) {
    const tunnels = (S.state && S.state.tunnels) || [];
    main.innerHTML = `
      <section class="card">
        <h2>${esc(t("nav_usage"))}</h2>
        <div class="row">
          <label class="field"><span>${esc(t("tunnel"))}</span>
            <select id="u-tunnel"><option value="">${esc(t("all_tunnels"))}</option>
              ${tunnels.map((x) => `<option value="${esc(x.id)}">${esc(x.name)}</option>`).join("")}
            </select></label>
          <label class="field"><span>${esc(t("period"))}</span>
            <select id="u-hours"><option value="24">${esc(t("last_24h"))}</option>
              <option value="168">${esc(t("last_7d"))}</option></select></label>
        </div>
        <div id="u-body" class="mt"><p class="hint">${esc(t("loading"))}</p></div>
      </section>`;

    const body = main.querySelector("#u-body");
    const load = async () => {
      const id = main.querySelector("#u-tunnel").value;
      const hours = Number(main.querySelector("#u-hours").value) || 24;
      const q = new URLSearchParams({ hours: String(hours) });
      if (id) q.set("tunnel", id);
      let data;
      try { data = await api("GET", `/api/usage?${q}`); } catch (e) { body.innerHTML = `<p class="err">${esc(e.message)}</p>`; return; }
      const series = data.series || [];
      const daily = data.daily || [];
      const rows = daily.map((p) => `<tr>
          <td dir="ltr">${esc(day(p.at))}</td>
          <td dir="ltr">${bytes(p.tx)}</td>
          <td dir="ltr">${bytes(p.rx)}</td>
          <td dir="ltr">${bytes((Number(p.tx) || 0) + (Number(p.rx) || 0))}</td>
        </tr>`).join("");
      body.innerHTML = `
        <h3>${esc(t("traffic_24h"))}</h3>
        ${sparkline(series)}
        <h3 class="mt">${esc(t("daily"))}</h3>
        ${rows ? `<div style="overflow:auto"><table>
          <thead><tr><th>${esc(t("date"))}</th><th>TX</th><th>RX</th><th>${esc(t("total"))}</th></tr></thead>
          <tbody>${rows}</tbody></table></div>` : `<p class="hint">${esc(t("no_data"))}</p>`}`;
    };
    main.querySelector("#u-tunnel").addEventListener("change", load);
    main.querySelector("#u-hours").addEventListener("change", load);
    load();
  }

  // ---- logs -------------------------------------------------------------

  function viewLogs(main) {
    const kinds = ["", "server", "tunnel", "panel", "auth"];
    main.innerHTML = `
      <section class="card">
        <h2>${esc(t("nav_terminal"))}</h2>
        <p class="hint">${esc(t("terminal_lead"))}</p>
        <div class="row">
          <label class="field"><span>${esc(t("filter"))}</span>
            <select id="l-kind">${kinds.map((k) => `<option value="${k}">${esc(k || t("all"))}</option>`).join("")}</select></label>
          <div class="field"><span>&nbsp;</span><button class="btn" id="l-refresh">${esc(t("refresh"))}</button></div>
        </div>
        <div id="l-body" class="mt"><p class="hint">${esc(t("loading"))}</p></div>
      </section>`;

    const body = main.querySelector("#l-body");
    const load = async () => {
      const kind = main.querySelector("#l-kind").value;
      let ev = [];
      try { ev = await api("GET", `/api/events?limit=200${kind ? `&kind=${encodeURIComponent(kind)}` : ""}`); } catch (e) { body.innerHTML = `<p class="err">${esc(e.message)}</p>`; return; }
      body.innerHTML = ev.length ? `<ul class="events">${ev.map((x) => `<li>
          <span class="hint" dir="ltr">${esc(when(x.at))}</span>
          <span class="lvl ${esc(x.level || "info")}">${esc(x.level || "info")}</span>
          <span dir="auto">${esc(x.message)}</span>
          ${x.detail ? `<br><span class="hint" dir="auto">${esc(x.detail)}</span>` : ""}
        </li>`).join("")}</ul>` : `<p class="hint">${esc(t("no_events"))}</p>`;
    };
    main.querySelector("#l-kind").addEventListener("change", load);
    main.querySelector("#l-refresh").addEventListener("click", load);
    load();
  }

  // ---- servers ----------------------------------------------------------

  function serverCard(s) {
    const cpu = Math.round(s.cpu_pct || 0), ram = Math.round(s.ram_pct || 0);
    return `<article class="card item-card ${s.online ? "is-up" : "is-down"}">
      <div class="ic-head">
        <div class="ic-title">${esc(s.name)}
          <span class="hint">${esc(s.agent_link || "")}</span>
          <span class="hint" dir="ltr">${esc(s.address)}:${esc(s.agent_port || "")}</span>
        </div>
        ${s.online ? `<span class="badge up">${esc(t("online"))}</span>` : `<span class="badge off">—</span>`}
      </div>
      <div class="ic-rows">
        <div class="ic-row"><span class="k">${esc(t("role"))}</span><span class="v">${esc(t("role_" + (s.role || "both")) || s.role)}${s.reverse ? ` · ${esc(t("reverse_short_on"))}` : ""}</span></div>
        <div class="ic-row"><span class="k">${esc(t("version"))}</span><span class="v" dir="ltr">${esc(s.version || "—")}</span></div>
        <div class="ic-row"><span class="k">${esc(t("last_seen"))}</span><span class="v">${esc(when(s.last_seen))}</span></div>
      </div>
      ${s.online ? `<div class="host-stats">
        <div class="hs">
          <div class="hs-top"><span class="hs-num num">${cpu}<small>%</small></span><span class="hs-label">${esc(t("cpu"))}</span></div>
          ${segBar(cpu, 24, cpu >= 85 ? "over" : cpu >= 60 ? "hot" : "")}
          <div class="hs-sub">${s.load1 != null ? `${esc(t("load"))} ${Number(s.load1).toFixed(2)}` : s.uptime_sec ? `${esc(t("up_for"))} ${uptimeStr(s.uptime_sec)}` : esc(s.version || "—")}</div>
        </div>
        <div class="hs">
          <div class="hs-top"><span class="hs-num num">${ram}<small>%</small></span><span class="hs-label">${esc(t("ram"))}</span></div>
          ${segBar(ram, 24, ram >= 85 ? "over" : ram >= 60 ? "hot" : "")}
          <div class="hs-sub">${s.uptime_sec ? `${esc(t("up_for"))} ${uptimeStr(s.uptime_sec)}` : esc(s.version || "—")}</div>
        </div>
      </div>` : ""}
      <div class="ic-foot">
        <button class="btn small" data-sact="reverse" data-id="${esc(s.id)}">${esc(t("reverse_agent"))}</button>
        <button class="btn small" data-sact="reconnect" data-id="${esc(s.id)}">${esc(t("reconnect"))}</button>
        <button class="btn small" data-sact="enroll" data-id="${esc(s.id)}">${esc(t("install_cmd"))}</button>
        <button class="btn small" data-sact="rotate" data-id="${esc(s.id)}">${esc(t("rotate"))}</button>
        <button class="btn small danger" data-sact="delete" data-id="${esc(s.id)}">${esc(t("remove"))}</button>
      </div>
    </article>`;
  }

  function viewServers(main) {
    const servers = S.state.servers || [];
    main.innerHTML = `
      <section class="card">
        <h2>${esc(t("nav_servers"))}</h2>
        ${servers.length ? `<div class="cards">${servers.map(serverCard).join("")}</div>` : `<p class="hint">${esc(t("empty_servers"))}</p>`}
      </section>

      <section class="card mt">
        <h2>${esc(t("add_server"))}</h2>
        <form id="srv-form">
          <div class="row">
            <label class="field"><span>${esc(t("name"))}</span><input id="srv-name" required></label>
            <label class="field"><span>${esc(t("address"))}</span><input id="srv-addr" dir="ltr" placeholder="203.0.113.10" required></label>
            <label class="field"><span>${esc(t("role"))}</span>
              <select id="srv-role">
                <option value="both">${esc(t("role_both"))}</option>
                <option value="entry">${esc(t("role_entry"))}</option>
                <option value="exit">${esc(t("role_exit"))}</option>
              </select></label>
          </div>
          <button class="btn primary" type="submit">${esc(t("add_server"))}</button>
        </form>
      </section>`;

    document.getElementById("srv-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      try {
        await api("POST", "/api/servers", {
          name: document.getElementById("srv-name").value.trim(),
          address: document.getElementById("srv-addr").value.trim(),
          role: document.getElementById("srv-role").value,
        });
        toast(t("create"), "ok");
        await refresh();
      } catch (e) { toast(e.message, "error"); }
    });

    main.querySelectorAll("[data-sact]").forEach((b) => {
      b.addEventListener("click", async () => {
        const id = b.dataset.id;
        const act = b.dataset.sact;
        try {
          if (act === "reverse") {
            const srv = (S.state.servers || []).find((x) => x.id === id);
            if (!srv) return;
            const r = await api("POST", `/api/servers/${encodeURIComponent(id)}/reverse`, { enabled: !srv.reverse });
            toast(t(r.reverse ? "reverse_short_on" : "reverse_short_off"), "ok");
            await refresh();
            return;
          }
          if (act === "reconnect") {
            const srv = (S.state.servers || []).find((x) => x.id === id) || {};
            modal(`<h2>${esc(t("reconnect"))}</h2>
              <p class="hint">${esc(t("reconnect_lead"))}</p>
              <form id="rc-form">
                <label class="field"><span>${esc(t("name"))}</span><input id="rc-name" value="${esc(srv.name || "")}"></label>
                <label class="field"><span>${esc(t("address"))}</span><input id="rc-addr" dir="ltr" value="${esc(srv.address || "")}"></label>
                <label class="field"><span>${esc(t("agent_port"))}</span><input id="rc-port" type="number" value="${esc(String(srv.agent_port || 29001))}"></label>
                <label class="field"><span>${esc(t("link_transport"))}</span><input id="rc-link" dir="ltr" value="${esc(srv.link_transport || "auto")}"></label>
                <button class="btn primary" type="submit">${esc(t("reconnect"))}</button>
              </form>`);
            document.getElementById("rc-form").addEventListener("submit", async (ev) => {
              ev.preventDefault();
              try {
                const r = await api("POST", `/api/servers/${encodeURIComponent(id)}/reconnect`, {
                  name: document.getElementById("rc-name").value.trim(),
                  address: document.getElementById("rc-addr").value.trim(),
                  agent_port: Number(document.getElementById("rc-port").value),
                  link_transport: document.getElementById("rc-link").value.trim(),
                });
                modal(`<h2>${esc(t("install_cmd"))}</h2><pre id="cmd">${esc(r.install || "")}</pre>
          <div class="cmd-actions"><button class="btn primary" data-copy="#cmd">${esc(t("copy"))}</button></div>`);
                await refresh();
              } catch (e) { toast(e.message, "error"); }
            });
            return;
          }
          if (act === "enroll") {
            const r = await api("POST", `/api/servers/${encodeURIComponent(id)}/enroll`, {});
            modal(`<h2>${esc(t("install_cmd"))}</h2>
              <p class="hint">${esc(t("expires") || "")}</p>
              <pre id="cmd">${esc(r.install || "")}</pre>
              <div class="cmd-actions"><button class="btn primary" data-copy="#cmd">${esc(t("copy"))}</button></div>`);
            return;
          }
          if (act === "rotate") {
            const r = await api("POST", `/api/servers/${encodeURIComponent(id)}/rotate`, {});
            modal(`<h2>${esc(t("rotate"))}</h2><pre id="cmd-rot">${esc(JSON.stringify(r, null, 2))}</pre>
              <div class="cmd-actions"><button class="btn primary" data-copy="#cmd-rot">${esc(t("copy"))}</button></div>`);
            await refresh();
            return;
          }
          if (act === "delete") {
            if (!confirm(t("confirm_delete"))) return;
            await api("DELETE", `/api/servers/${encodeURIComponent(id)}`);
            await refresh();
          }
        } catch (e) { toast(e.message, "error"); }
      });
    });
  }

  // ---- tunnels ----------------------------------------------------------

  function viewTunnels(main) {
    const st = S.state;
    const tunnels = st.tunnels || [];
    const servers = st.servers || [];
    const opts = servers.map((s) => `<option value="${esc(s.id)}">${esc(s.name)}</option>`).join("");
    const canCreate = servers.length >= 2;

    main.innerHTML = `
      <div class="view-head">
        <h2>${esc(t("tunnels"))} <span class="count-badge">${tunnels.length}</span></h2>
        <span class="head-btns">
          <button class="btn" id="tun-restart-all">${esc(t("restart_all"))}</button>
          <button class="btn primary" id="tun-add">${esc(t("new_tunnel"))}</button>
        </span>
      </div>
      ${tunnelCards(tunnels)}

      <section class="card mt">
        <h2>${esc(t("new_tunnel"))}</h2>
        ${canCreate ? `<form id="tun-form">
          <div class="row">
            <label class="field"><span>${esc(t("name"))}</span><input id="t-name" required></label>
            <label class="field"><span>${esc(t("entry"))}</span><select id="t-entry">${opts}</select></label>
            <label class="field"><span>${esc(t("exit"))}</span><select id="t-exit">${opts}</select></label>
            <label class="field"><span>${esc(t("transport"))}</span><select id="t-transport">${TRANSPORTS.map((x) => `<option value="${x}">${x}</option>`).join("")}</select></label>
            <label class="field"><span>${esc(t("direction"))}</span>
              <select id="t-direction">
                <option value="direct">${esc(t("direct"))}</option>
                <option value="reverse">${esc(t("reverse"))}</option>
              </select></label>
          </div>
          <p class="hint" id="t-transport-hint" hidden></p>
          <div class="row">
            <label class="field"><span>${esc(t("quota_gb"))}</span><input id="t-quota" type="number" min="0" step="0.1" value="0" dir="ltr"></label>
            <label class="field"><span>${esc(t("rate_mbps"))}</span><input id="t-rate" type="number" min="0" step="0.1" value="0" dir="ltr"></label>
          </div>
          <p class="hint">${esc(t("quota_hint"))}</p>
          <h3>${esc(t("forwards"))}</h3>
          <div id="fw-list"></div>
          <button type="button" class="btn small" id="fw-add">${esc(t("add_forward"))}</button>
          <p class="err" id="t-err" hidden></p>
          <div class="row-actions mt">
            <button class="btn" type="button" id="t-check">${esc(t("preflight"))}</button>
            <button class="btn primary" type="submit">${esc(t("create_tunnel"))}</button>
          </div>
        </form>` : `<p class="hint">${esc(t("need_two"))}</p>`}
      </section>`;

    wireTunnelActions(main);
    const addBtn = document.getElementById("tun-add");
    if (addBtn) addBtn.addEventListener("click", () => {
      const f = document.getElementById("tun-form");
      if (f) f.scrollIntoView({ behavior: "smooth", block: "start" });
    });
    const raBtn = document.getElementById("tun-restart-all");
    if (raBtn) raBtn.addEventListener("click", async () => {
      try {
        for (const x of tunnels) await api("POST", `/api/tunnels/${encodeURIComponent(x.id)}/restart`, {});
        toast(t("restart_all"), "ok");
        await refresh();
      } catch (e) { toast(e.message, "error"); }
    });
    if (!canCreate) return;

    const list = document.getElementById("fw-list");
    const addRow = (port, proto, backends) => {
      const div = document.createElement("div");
      div.className = "fw";
      div.innerHTML = `
        <input class="fw-port" type="number" min="1" max="65535" placeholder="${esc(t("listen_port"))}" value="${port || ""}" dir="ltr">
        <select class="fw-proto">
          <option value="tcp">tcp</option><option value="udp">udp</option><option value="both">both</option>
        </select>
        <input class="fw-back" placeholder="127.0.0.1:80" value="${esc(backends || "")}" dir="ltr">
        <button type="button" class="btn small danger" aria-label="${esc(t("remove"))}">×</button>`;
      div.querySelector("select").value = proto || "tcp";
      div.querySelector("button").addEventListener("click", () => div.remove());
      list.appendChild(div);
    };
    addRow("443", "both", "127.0.0.1:443");
    document.getElementById("fw-add").addEventListener("click", () => addRow("", "tcp", ""));

    const tsel = document.getElementById("t-transport");
    const tdir = document.getElementById("t-direction");
    const thint = document.getElementById("t-transport-hint");
    const syncTransport = () => {
      const tr = tsel.value;
      const directOnly = DIRECT_ONLY_TRANSPORTS.includes(tr);
      const reverseOpt = tdir.querySelector('option[value="reverse"]');
      reverseOpt.disabled = directOnly;
      if (directOnly && tdir.value === "reverse") tdir.value = "direct";
      const msgs = [];
      if (RAW_TRANSPORTS.includes(tr)) msgs.push(t("raw_carrier"));
      if (directOnly) msgs.push(t("direct_only"));
      thint.textContent = msgs.join(" · ");
      thint.hidden = msgs.length === 0;
    };
    tsel.addEventListener("change", syncTransport);
    tdir.addEventListener("change", syncTransport);
    syncTransport();

    const readDraft = () => {
      const forwards = [...list.querySelectorAll(".fw")].map((d) => ({
        listen_port: Number(d.querySelector(".fw-port").value) || 0,
        protocol: d.querySelector(".fw-proto").value,
        backends: d.querySelector(".fw-back").value.split(",").map((x) => x.trim()).filter(Boolean),
      })).filter((f) => f.listen_port > 0);
      return {
        name: document.getElementById("t-name").value.trim(),
        entry: document.getElementById("t-entry").value,
        exit: document.getElementById("t-exit").value,
        transport: document.getElementById("t-transport").value,
        direction: document.getElementById("t-direction").value,
        enabled: true,
        forwards,
        options: {
          quota_gb: Number(document.getElementById("t-quota").value) || 0,
          rate_limit_mbps: Number(document.getElementById("t-rate").value) || 0,
        },
      };
    };

    document.getElementById("t-check").addEventListener("click", async () => {
      const err = document.getElementById("t-err");
      err.hidden = true;
      try {
        const r = await api("POST", "/api/tunnels/preflight", readDraft());
        const checks = (r && (r.checks || r)) || [];
        const lines = (Array.isArray(checks) ? checks : []).map((c) =>
          `${c.ok ? "✓" : "✗"} ${c.name || ""}: ${c.detail || ""}`);
        modal(`<h2>${esc(t("preflight"))}</h2><pre>${esc(lines.join("\n") || JSON.stringify(r, null, 2))}</pre>`);
      } catch (e) {
        err.textContent = e.message;
        err.hidden = false;
      }
    });

    document.getElementById("tun-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const err = document.getElementById("t-err");
      err.hidden = true;
      const draft = readDraft();
      if (draft.entry === draft.exit) {
        err.textContent = "entry and exit must differ";
        err.hidden = false;
        return;
      }
      try {
        await api("POST", "/api/tunnels", draft);
        toast(t("create_tunnel"), "ok");
        await refresh();
      } catch (e) {
        const probs = e.data && e.data.problems;
        err.textContent = probs ? probs.join(" · ") : e.message;
        err.hidden = false;
      }
    });
  }

  // ---- settings ---------------------------------------------------------

  async function viewSettings(main) {
    let settings = {};
    try { settings = await api("GET", "/api/settings"); } catch { /* the page still renders */ }
    main.innerHTML = `
      <div class="grid cols-2">
        <section class="card">
          <h2>${esc(t("appearance"))}</h2>
          <p class="hint">${esc(t("appearance_hint"))}</p>
          <div class="row">
            <label class="field"><span>${esc(t("theme"))}</span>
              <span class="seg">
                <button type="button" data-theme-opt="dark">${esc(t("theme_night"))}</button>
                <button type="button" data-theme-opt="light">${esc(t("theme_dawn"))}</button>
              </span></label>
            <label class="field"><span>${esc(t("accent"))}</span>
              <span class="swatches">${ACCENTS.map((a) => `<button type="button" class="swatch" data-accent-opt="${a.id}" style="background:${a.c}" aria-label="${a.id}" aria-pressed="false"></button>`).join("")}</span></label>
            <label class="field"><span>${esc(t("preset"))}</span>
              <button type="button" class="btn small preset-btn" data-preset="backpack">${esc(t("preset_backpack"))}</button></label>
          </div>
        </section>

        <section class="card">
          <h2>${esc(t("language"))}</h2>
          <form id="lang-form">
            <div class="row">
              <label class="field"><span>${esc(t("language"))}</span>
                <select id="lang">
                  <option value="fa">فارسی</option>
                  <option value="en">English</option>
                </select></label>
            </div>
            <button class="btn primary" type="submit">${esc(t("save"))}</button>
          </form>
        </section>

        <section class="card">
          <h2>${esc(t("change_password"))}</h2>
          <form id="pw-form">
            <div class="row">
              <label class="field"><span>${esc(t("current_password"))}</span><input type="password" id="old-pw" dir="ltr" required></label>
              <label class="field"><span>${esc(t("new_password"))}</span><input type="password" id="new-pw" dir="ltr" minlength="8" required></label>
            </div>
            <button class="btn primary" type="submit">${esc(t("save"))}</button>
          </form>
        </section>

        <section class="card">
          <h2>${esc(t("backup"))}</h2>
          <p class="hint">${esc(t("backup_lead"))}</p>
          <form id="backup-form">
            <label class="field"><span>${esc(t("password"))}</span><input type="password" id="bpass" dir="ltr" minlength="12" required></label>
            <div class="row-actions mt">
              <button class="btn primary" type="submit">${esc(t("export"))}</button>
            </div>
          </form>
          <form id="restore-form" class="mt">
            <label class="field"><span>${esc(t("import"))}</span><input type="file" id="bfile" accept=".json,.g7x,.bin,application/json,application/octet-stream"></label>
            <label class="field"><span>${esc(t("password"))}</span><input type="password" id="rpass" dir="ltr" minlength="12" required></label>
            <button class="btn mt" type="submit">${esc(t("import"))}</button>
          </form>
        </section>

        <section class="card">
          <h2>${esc(t("acme"))}</h2>
          <p class="hint">${esc(t("acme_lead"))}</p>
          <form id="acme-form">
            <div class="row">
              <label class="field"><span>${esc(t("domain"))}</span>
                <input id="acme-domain" dir="ltr" value="${esc(settings.panel_domain || "")}" placeholder="panel.example.com"></label>
              <label class="field"><span>${esc(t("email"))}</span>
                <input id="acme-email" dir="ltr" type="email" value="${esc(settings.panel_email || "")}" placeholder="you@example.com"></label>
            </div>
            <div class="row">
              <label class="field"><span>${esc(t("acme_on"))}</span>
                <input id="acme-on" type="checkbox" ${settings.panel_acme === "0" ? "" : "checked"}></label>
              <label class="field"><span>${esc(t("speedtest"))}</span>
                <input id="sp-enabled" type="checkbox" ${settings.speedtest_enabled === "0" ? "" : "checked"}></label>
            </div>
            <button class="btn primary" type="submit">${esc(t("save"))}</button>
          </form>
        </section>

        <section class="card">
          <h2>${esc(t("telegram"))}</h2>
          <p class="hint">${esc(t("telegram_lead"))}</p>
          <form id="tg-form">
            <label class="field"><span>${esc(t("token"))}</span>
              <input id="tg-token" dir="ltr" autocomplete="off" placeholder="${esc(settings.telegram_token || "")}"></label>
            <div class="row">
              <label class="field"><span>${esc(t("admins"))}</span>
                <input id="tg-admins" dir="ltr" value="${esc(settings.telegram_admins || "")}" placeholder="-100123456789"></label>
              <label class="field"><span>${esc(t("proxy"))}</span>
                <input id="tg-proxy" dir="ltr" placeholder="socks5://127.0.0.1:1080"></label>
            </div>
            <label class="field"><span>${esc(t("api_base"))}</span>
              <input id="tg-base" dir="ltr" value="${esc(settings.telegram_api_base || "")}" placeholder="https://api.telegram.org"></label>
            <div class="row-actions mt">
              <button class="btn primary" type="submit">${esc(t("save"))}</button>
              <button class="btn" type="button" id="tg-pair">${esc(t("pair"))}</button>
              <button class="btn" type="button" id="tg-test">${esc(t("send_test"))}</button>
            </div>
          </form>
          <p class="hint mt" id="tg-state"></p>
          <p class="hint" id="tg-code" hidden></p>
        </section>

        <section class="card">
          <h2>${esc(t("sessions"))}</h2>
          <div id="session-list" class="hint">…</div>
          <div class="mt"><button class="btn" id="logout">${esc(t("logout"))}</button></div>
        </section>

        <section class="card">
          <h2>${esc(t("updates"))}</h2>
          <p class="hint">${esc(t("updates_lead"))}</p>
          <div style="overflow:auto"><table>
            <thead><tr><th>${esc(t("server"))}</th><th>${esc(t("version_label"))}</th></tr></thead>
            <tbody>
              <tr><td>${esc(t("panel"))}</td><td dir="ltr">${esc((S.state && S.state.info && S.state.info.version) || "—")}</td></tr>
              ${((S.state && S.state.servers) || []).map((s) => `<tr><td>${esc(s.name)}</td><td dir="ltr">${esc(s.version || "—")}</td></tr>`).join("")}
            </tbody></table></div>
          <div class="row-actions mt">
            <button class="btn" type="button" id="upd-check">${esc(t("check_updates"))}</button>
            <button class="btn" type="button" id="upd-panel">${esc(t("update_panel"))}</button>
            <button class="btn" type="button" id="upd-agents">${esc(t("update_agents"))}</button>
            <button class="btn" type="button" id="dl-install">${esc(t("download_again"))}</button>
          </div>
          <p class="hint" id="upd-status" role="status"></p>
        </section>
      </div>`;

    bindAppearance(main);

    const updStatus = () => document.getElementById("upd-status");
    const runUpdateCheck = async () => {
      try {
        const r = await api("GET", "/api/update/check");
        S.updateCheck = r;
        const el = updStatus();
        if (r.error) {
          el.textContent = r.error;
          toast(r.error, "error");
          return r;
        }
        el.textContent = r.available
          ? `${t("update_available")}: ${r.manifest.version} (${r.current})`
          : `${t("up_to_date")} (${r.current})`;
        return r;
      } catch (e) {
        toast(e.message, "error");
        return null;
      }
    };
    const runUpdateApply = async (target) => {
      const chk = await runUpdateCheck();
      if (!chk || chk.error || !chk.available) return;
      let confirmMajor = false;
      if (chk.major) {
        if (!confirm(t("major_confirm"))) return;
        confirmMajor = true;
      }
      try {
        const res = await api("POST", "/api/update/apply", { target, confirm_major: confirmMajor });
        if (target === "panel") {
          updStatus().textContent = t("panel_restarting");
          toast(t("panel_restarting"), "ok");
        } else {
          toast(`${t("update_agents")}: ${res.queued ?? 0}`, "ok");
        }
      } catch (e) {
        toast(e.message, "error");
      }
    };
    document.getElementById("upd-check").addEventListener("click", () => runUpdateCheck());
    document.getElementById("upd-panel").addEventListener("click", () => runUpdateApply("panel"));
    document.getElementById("upd-agents").addEventListener("click", () => runUpdateApply("agents"));
    document.getElementById("dl-install").addEventListener("click", () => {
      if (!settings.installer_url) { toast(t("no_data"), "error"); return; }
      const a = document.createElement("a");
      a.href = settings.installer_url;
      a.download = "";
      a.rel = "noopener";
      document.body.appendChild(a);
      a.click();
      a.remove();
    });

    const sel = document.getElementById("lang");
    sel.value = settings.language || S.lang;

    document.getElementById("lang-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      try {
        await api("PUT", "/api/settings", { language: sel.value });
        S.lang = sel.value;
        localStorage.setItem("g7x.lang", S.lang);
        applyDir();
        toast(t("save"), "ok");
        paint();
      } catch (e) { toast(e.message, "error"); }
    });

    document.getElementById("pw-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      try {
        await api("POST", "/api/password", {
          current: document.getElementById("old-pw").value,
          new: document.getElementById("new-pw").value,
        });
        toast(t("save"), "ok");
        ev.target.reset();
      } catch (e) { toast(e.message, "error"); }
    });

    document.getElementById("backup-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      try {
        const res = await fetch("/api/backup/export", {
          method: "POST",
          credentials: "same-origin",
          headers: { "Content-Type": "application/json", "X-CSRF": S.csrf },
          body: JSON.stringify({ passphrase: document.getElementById("bpass").value }),
        });
        if (!res.ok) throw new Error((await res.text()) || res.statusText);
        const blob = await res.blob();
        const a = document.createElement("a");
        a.href = URL.createObjectURL(blob);
        a.download = "ghost7x-backup.g7x";
        a.click();
        URL.revokeObjectURL(a.href);
      } catch (e) { toast(e.message, "error"); }
    });

    document.getElementById("restore-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const f = document.getElementById("bfile").files[0];
      if (!f) return toast(t("import"), "error");
      try {
        const file = await f.text();
        await api("POST", "/api/backup/import", {
          passphrase: document.getElementById("rpass").value,
          file,
        });
        toast(t("save"), "ok");
        await refresh();
      } catch (e) { toast(e.message, "error"); }
    });

    const tgState = async () => {
      const box = document.getElementById("tg-state");
      if (!box) return;
      try {
        const s = await api("GET", "/api/telegram");
        const label = s.state === "running" ? t("tg_running") : s.state === "error" ? t("tg_error") : t("tg_disabled");
        const extra = [s.token_hint ? `token …${s.token_hint}` : "", s.chat ? `chat ${s.chat}` : "", s.error || ""]
          .filter(Boolean).join(" · ");
        box.textContent = extra ? `${label} · ${extra}` : label;
      } catch { box.textContent = ""; }
    };

    document.getElementById("tg-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      try {
        const body = {
          telegram_admins: document.getElementById("tg-admins").value.trim(),
          telegram_api_base: document.getElementById("tg-base").value.trim(),
        };
        const token = document.getElementById("tg-token").value.trim();
        const proxy = document.getElementById("tg-proxy").value.trim();
        if (token) body.telegram_token = token;
        if (proxy) body.telegram_proxy = proxy;
        await api("PUT", "/api/settings", body);
        toast(t("save"), "ok");
        setTimeout(tgState, 1200);
      } catch (e) { toast(e.message, "error"); }
    });

    document.getElementById("tg-pair").addEventListener("click", async () => {
      const out = document.getElementById("tg-code");
      try {
        const r = await api("POST", "/api/telegram/pair", {});
        out.hidden = false;
        out.innerHTML = `${esc(t("tg_pair_lead"))} <code dir="ltr">${esc(r.command)}</code>
          <br><span class="hint">${Math.round((r.expires_in || 0) / 60)} min</span>`;
      } catch (e) { toast(e.message, "error"); }
    });

    document.getElementById("tg-test").addEventListener("click", async () => {
      try {
        await api("POST", "/api/telegram/test", {});
        toast(t("tg_sent"), "ok");
      } catch (e) { toast(e.message, "error"); }
    });

    tgState();

    const acmeForm = document.getElementById("acme-form");
    if (acmeForm) {
      acmeForm.addEventListener("submit", async (ev) => {
        ev.preventDefault();
        try {
          await api("PUT", "/api/settings", {
            panel_domain: document.getElementById("acme-domain").value.trim(),
            panel_email: document.getElementById("acme-email").value.trim(),
            panel_acme: document.getElementById("acme-on").checked ? "1" : "0",
            speedtest_enabled: document.getElementById("sp-enabled").checked ? "1" : "0",
          });
          toast(t("restart_needed"), "ok");
        } catch (e) { toast(e.message, "error"); }
      });
    }

    document.getElementById("logout").addEventListener("click", () => doLogout());

    try {
      const list = await api("GET", "/api/sessions");
      const box = document.getElementById("session-list");
      if (box) {
        box.innerHTML = (list || []).map((s) => `<p>${esc(s.user_agent || s.ua || "session")} · ${esc(when(s.created_at || s.at))}</p>`).join("") || "—";
      }
    } catch { /* ignore */ }
  }

  // ---- manage -----------------------------------------------------------
  // BackPack's Manage tab: everything that is not a tunnel list or a
  // test — servers, private networks, usage and all panel settings, on
  // one page. Each section is rendered by its existing view function
  // into its own container (they set innerHTML on the container and wire
  // by id, which works because the containers are in the document).
  async function viewManage(main) {
    main.innerHTML = `
      <section class="card"><h2>${esc(t("nav_manage"))}</h2><p class="hint">${esc(t("manage_lead"))}</p></section>
      <div id="mg-servers" class="mt"></div>
      <div id="mg-networks" class="mt"></div>
      <div id="mg-usage" class="mt"></div>
      <div id="mg-settings" class="mt"></div>`;
    viewServers(document.getElementById("mg-servers"));
    viewNetworks(document.getElementById("mg-networks"));
    viewUsage(document.getElementById("mg-usage"));
    await viewSettings(document.getElementById("mg-settings"));
  }

  // ---- networks ---------------------------------------------------------

  function viewNetworks(main) {
    const st = S.state;
    const nets = st.networks || [];
    const servers = st.servers || [];
    const opts = servers.map((s) => `<option value="${esc(s.id)}">${esc(s.name)}</option>`).join("");
    main.innerHTML = `
      <section class="card">
        <h2>${esc(t("nav_networks"))}</h2>
        <p class="hint">${esc(t("linktest_lead"))}</p>
        ${nets.length ? `<div style="overflow:auto"><table>
          <thead><tr><th>${esc(t("name"))}</th><th>${esc(t("kind"))}</th><th>${esc(t("endpoints"))}</th>
            <th>${esc(t("status"))}</th><th>${esc(t("actions"))}</th></tr></thead>
          <tbody>${nets.map((n) => {
            const ns = n.status || {};
            const cls = ns.state === "up" ? "up" : ns.state === "error" ? "down" : "off";
            const label = ns.state === "up" ? t("link_up") : ns.state === "error" ? t("link_error") : t("link_down");
            return `<tr>
              <td>${esc(n.name)}</td>
              <td dir="ltr">${esc(n.kind)}${n.vni ? ` · vni ${esc(n.vni)}` : ""}</td>
              <td dir="ltr">${esc(n.a_name || n.a)} ${esc(n.a_address)} ↔ ${esc(n.b_name || n.b)} ${esc(n.b_address)}</td>
              <td><span class="badge ${cls}">${esc(label)}</span>${ns.error ? `<br><span class="err">${esc(ns.error)}</span>` : ""}</td>
              <td><div class="row-actions">
                <button class="btn small" data-nact="linktest" data-id="${esc(n.id)}">${esc(t("linktest"))}</button>
                <button class="btn small" data-nact="toggle" data-id="${esc(n.id)}">${esc(t("toggle"))}</button>
                <button class="btn small danger" data-nact="delete" data-id="${esc(n.id)}">${esc(t("remove"))}</button>
              </div></td></tr>`;
          }).join("")}</tbody></table></div>` : `<p class="hint">${esc(t("no_networks"))}</p>`}
      </section>

      <section class="card mt">
        <h2>${esc(t("new_network"))}</h2>
        ${servers.length >= 2 ? `<form id="net-form">
          <div class="row">
            <label class="field"><span>${esc(t("name"))}</span><input id="n-name" required></label>
            <label class="field"><span>${esc(t("kind"))}</span><select id="n-kind">
              <option value="gre">GRE</option><option value="vxlan">VXLAN</option></select></label>
            <label class="field"><span>${esc(t("a_server"))}</span><select id="n-a">${opts}</select></label>
            <label class="field"><span>${esc(t("b_server"))}</span><select id="n-b">${opts}</select></label>
          </div>
          <div class="row">
            <label class="field"><span>${esc(t("a_address"))}</span><input id="n-aa" dir="ltr" placeholder="10.77.0.1" required></label>
            <label class="field"><span>${esc(t("b_address"))}</span><input id="n-ba" dir="ltr" placeholder="10.77.0.2" required></label>
            <label class="field"><span>${esc(t("vni"))}</span><input id="n-vni" type="number" min="1" max="16777215" value="100" dir="ltr"></label>
            <label class="field"><span>${esc(t("mtu"))}</span><input id="n-mtu" type="number" min="576" max="9000" value="1400" dir="ltr"></label>
          </div>
          <p class="err" id="n-err" hidden></p>
          <button class="btn primary" type="submit">${esc(t("new_network"))}</button>
        </form>` : `<p class="hint">${esc(t("need_two"))}</p>`}
      </section>`;

    main.querySelectorAll("[data-nact]").forEach((b) => {
      b.addEventListener("click", async () => {
        const id = b.dataset.id;
        try {
          if (b.dataset.nact === "delete") {
            if (!confirm(t("confirm_delete"))) return;
            await api("DELETE", `/api/networks/${encodeURIComponent(id)}`);
          } else if (b.dataset.nact === "toggle") {
            await api("POST", `/api/networks/${encodeURIComponent(id)}/toggle`, {});
          } else if (b.dataset.nact === "linktest") {
            const n = nets.find((x) => x.id === id);
            if (!n) return;
            const host = n.b_endpoint || (st.servers || []).find((s) => s.id === n.b)?.address?.split(":")[0] || "";
            const r = await api("POST", "/api/linktest", { server_id: n.a, host, port: 443, count: 10 });
            const c = await pollCommand(r.command);
            const lt = JSON.parse(c.result);
            modal(`<h2>${esc(t("linktest"))} · ${esc(n.name)}</h2>
              <pre dir="ltr">${esc(JSON.stringify(lt, null, 2))}</pre>
              <p><strong>${esc(t("recommend"))}:</strong> ${esc(lt.recommend)} — ${esc(lt.reason)}</p>`);
            return;
          }
          await refresh();
        } catch (e) { toast(e.message, "error"); }
      });
    });

    const form = document.getElementById("net-form");
    if (!form) return;
    form.addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const err = document.getElementById("n-err");
      err.hidden = true;
      try {
        await api("POST", "/api/networks", {
          name: document.getElementById("n-name").value.trim(),
          kind: document.getElementById("n-kind").value,
          a: document.getElementById("n-a").value,
          b: document.getElementById("n-b").value,
          a_address: document.getElementById("n-aa").value.trim(),
          b_address: document.getElementById("n-ba").value.trim(),
          vni: Number(document.getElementById("n-vni").value) || 0,
          mtu: Number(document.getElementById("n-mtu").value) || 1400,
          enabled: true,
        });
        toast(t("new_network"), "ok");
        await refresh();
      } catch (e) {
        err.textContent = e.message;
        err.hidden = false;
      }
    });
  }

  // ---- speed test -------------------------------------------------------

  async function pollCommand(id, ms) {
    const end = Date.now() + (ms || 90000);
    while (Date.now() < end) {
      const c = await api("GET", `/api/commands/${encodeURIComponent(id)}`);
      if (c.done) return c;
      await new Promise((r) => setTimeout(r, 500));
    }
    throw new Error("timeout");
  }

  function viewSpeedtest(main) {
    const tunnels = (S.state.tunnels || []).filter((x) => x.enabled !== false);
    main.innerHTML = `
      <section class="card">
        <h2>${esc(t("nav_test"))}</h2>
        <p class="hint">${esc(t("speedtest_page_lead"))}</p>
        ${tunnels.length ? `<form id="sp-form">
          <div class="row">
            <label class="field"><span>${esc(t("tunnels"))}</span><select id="sp-tunnel">
              ${tunnels.map((x) => `<option value="${esc(x.id)}" ${S.preset === x.id ? "selected" : ""}>${esc(x.name)}</option>`).join("")}
            </select></label>
            <label class="field"><span>${esc(t("streams"))}</span><input id="sp-streams" type="number" min="1" max="16" value="4" dir="ltr"></label>
            <label class="field"><span>${esc(t("seconds"))}</span><input id="sp-seconds" type="number" min="3" max="30" value="10" dir="ltr"></label>
          </div>
          <button class="btn primary" type="submit">${esc(t("start_test"))}</button>
        </form>
        <div id="sp-out" class="mt" aria-live="polite"></div>` : `<p class="hint">${esc(t("no_tunnels"))}</p>`}
      </section>`;

    const form = document.getElementById("sp-form");
    if (!form) return;
    form.addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const out = document.getElementById("sp-out");
      out.innerHTML = `<p class="hint">…</p>`;
      try {
        const id = document.getElementById("sp-tunnel").value;
        const r = await api("POST", `/api/tunnels/${encodeURIComponent(id)}/speedtest`, {
          streams: Number(document.getElementById("sp-streams").value) || 4,
          seconds: Number(document.getElementById("sp-seconds").value) || 10,
        });
        const c = await pollCommand(r.command);
        if (c.result.startsWith("speedtest failed:")) throw new Error(c.result.replace("speedtest failed:", "").trim());
        const res = JSON.parse(c.result);
        const samples = res.samples_ms || [];
        const max = Math.max(1, ...samples);
        const bars = samples.map((v, i) => {
          const bh = Math.max(1, Math.round((v / max) * 90));
          return `<rect x="${i * (300 / Math.max(1, samples.length))}" y="${100 - bh}" width="${Math.max(1, 300 / Math.max(1, samples.length) - 1)}" height="${bh}"></rect>`;
        }).join("");
        out.innerHTML = `
          <div class="grid cols-3">
            <div class="card stat"><span class="label">${esc(t("mbps"))}</span><strong dir="ltr">${esc((res.mbps || 0).toFixed(1))}</strong></div>
            <div class="card stat"><span class="label">${esc(t("best"))}</span><strong dir="ltr">${esc((res.best_mbps || 0).toFixed(1))}</strong></div>
            <div class="card stat"><span class="label">${esc(t("p95"))}</span><strong dir="ltr">${esc((res.p95_mbps || 0).toFixed(1))}</strong></div>
          </div>
          <p dir="ltr" class="hint">RTT ${esc((res.rtt_ms || 0).toFixed(1))} ms · loss ${esc((res.loss_pct || 0).toFixed(1))}% · ${esc(res.streams)} streams · ${esc(res.bytes)} bytes</p>
          <svg class="spark" viewBox="0 0 300 100" role="img" aria-label="${esc(t("nav_speedtest"))}">${bars}</svg>`;
      } catch (e) {
        out.innerHTML = `<p class="err">${esc(e.message)}</p>`;
      }
    });
  }

  // ---- help and command palette ----------------------------------------

  function installPalette() {
    if (document.getElementById("palette")) return;
    const wrap = document.createElement("div");
    wrap.id = "palette";
    wrap.className = "palette";
    wrap.hidden = true;
    wrap.innerHTML = `<div class="palette-box" role="dialog" aria-label="${esc(t("palette_hint"))}"><p class="hint palette-title">${esc(t("palette_hint"))}</p><input id="palette-input" placeholder="${esc(t("palette_hint"))}" aria-label="${esc(t("palette_hint"))}"><div id="palette-list"></div></div>`;
    document.body.appendChild(wrap);
    const input = wrap.querySelector("#palette-input");
    const list = wrap.querySelector("#palette-list");
    const items = () => {
      const views = ["overview", "test", "tunnels", "terminal", "manage"];
      const out = views.map((v) => ({ label: t("nav_" + v) || v, view: v }));
      for (const tun of (S.state?.tunnels || [])) out.push({ label: tun.name, view: "test", tunnel: tun.id });
      return out;
    };
    const render = () => {
      const q = input.value.trim().toLowerCase();
      const found = items().filter((x) => x.label.toLowerCase().includes(q)).slice(0, 8);
      list.innerHTML = found.map((x, i) => `<button type="button" data-i="${i}" class="${i === 0 ? "active" : ""}">${esc(x.label)}</button>`).join("");
      list.querySelectorAll("button").forEach((b) => b.addEventListener("click", () => {
        const x = found[Number(b.dataset.i)];
        if (!x) return;
        S.view = x.view;
        if (x.tunnel) S.preset = x.tunnel;
        close();
        paint();
      }));
      return found;
    };
    const close = () => { wrap.hidden = true; input.value = ""; };
    input.addEventListener("input", render);
    input.addEventListener("keydown", (ev) => {
      if (ev.key === "Escape") return close();
      if (ev.key !== "Enter") return;
      const found = render();
      if (found[0]) {
        S.view = found[0].view;
        if (found[0].tunnel) S.preset = found[0].tunnel;
        close();
        paint();
      }
    });
    wrap.addEventListener("click", (ev) => { if (ev.target === wrap) close(); });
    document.addEventListener("keydown", (ev) => {
      if ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === "k") {
        ev.preventDefault();
        wrap.hidden = false;
        input.focus();
        render();
      }
    });
  }

  function positionTour() {
    if (localStorage.getItem("g7x.tour") === "1") return;
    setTimeout(() => {
      if (document.getElementById("modal-root")?.innerHTML) return;
      if (!document.getElementById("modal-root")) return;
      const close = modal(`<h2>Ghost7X</h2><p>${esc(t("tour_lead"))}</p>
        <button class="btn primary" id="tour-ok">${esc(t("tour_ok"))}</button>`);
      const ok = document.getElementById("tour-ok");
      if (ok) ok.addEventListener("click", () => {
        localStorage.setItem("g7x.tour", "1");
        close();
      });
    }, 600);
  }

  boot();
})();
