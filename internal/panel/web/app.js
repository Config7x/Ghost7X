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
      nav_servers: "سرورها",
      nav_tunnels: "تونل‌ها",
      nav_usage: "مصرف",
      nav_networks: "شبکه‌ها",
      nav_speedtest: "تست سرعت",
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
      last_22: "در ۲۲ اندازه‌گیری آخر",
      history: "سوابق",
      restart_all: "ری‌استارت همه",
      ov_lead: "وضعیت کلی پنل.",
      ov_traffic: "ترافیک امروز",
      manage_lead: "سرورها، شبکه‌ها، مصرف و تنظیمات پنل.",
      terminal_lead: "رویدادهای پنل و ایجنت‌ها، جدیدترین اول.",
      no_limit: "۰ یعنی بدون محدودیت.",
      quota_gb: "سهمیه (گیگابایت)",
      rate_mbps: "محدودیت سرعت (Mbps)",
      quota_hint: "۰ یعنی بدون سهمیه. عبور از سهمیه تونل را خودکار خاموش می‌کند.",
      speedtest: "تست سرعت",
      start_test: "شروع تست",
      speedtest_page_lead: "تست از مسیر واقعی تونل اجرا می‌شود: چند استریم رمزگذاری‌شده تا سینک خروجی.",
      streams: "استریم",
      seconds: "ثانیه",
      best: "اوج",
      p95: "صدک ۹۵",
      recommend: "پیشنهاد",
      linktest: "تست لینک",
      linktest_lead: "RTT، افت و پیشنهاد ترنسپورت را بین دو سرور می‌سنجد.",
      no_networks: "هنوز شبکه‌ای ساخته نشده است.",
      new_network: "شبکه تازه",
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
      palette_hint: "رفتن به بخش یا تونل… (Ctrl+K یا دکمه جستجو)",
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
      all_tunnels: "همه تونل‌ها",
      loading: "در حال بارگذاری…",
      no_data: "داده‌ای نیست",
      diagnose: "تشخیص",
      diagnose_lead: "بررسی سلامت تونل‌ها روی ایجنت‌ها اجرا می‌شود و نتیجه در همین صفحه نشان داده می‌شود.",
      diagnose_started: "درخواست تشخیص ارسال شد",
      rtt: "تأخیر",
      loss: "افت بسته",
      tunnel: "تونل",
      server: "سرور",
      filter: "فیلتر",
      updates: "به‌روزرسانی",
      updates_lead: "نسخه فعلی پنل و ایجنت‌ها. به‌روزرسانی با اجرای دوباره اسکریپت نصب انجام می‌شود.",
      version_label: "نسخه",
      download_again: "دانلود مجدد",
      servers_total: "سرورها",
      online: "آنلاین",
      tunnels_up: "تونل فعال",
      traffic_24h: "ترافیک ۲۴ ساعت",
      tunnels: "تونل‌ها",
      no_tunnels: "هنوز تونلی ساخته نشده است.",
      name: "نام",
      transport: "حامل",
      rtt: "تأخیر",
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
      problems: "مشکل",
      down_reason: "علت قطعی",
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
      accent: "رنگ",
      all_ok: "همه سالم‌اند",
      empty_servers_title: "هنوز سروری اضافه نشده",
      empty_servers_lead: "دو سرور اضافه کنید — یکی ورودی (ایران) و یکی خروجی (خارج) — تا اولین تونل را بسازید.",
      view_all: "مشاهده همه",
      total: "مجموع",
      expires: "توکن نصب موقت است؛ هرچه زودتر روی سرور اجرا کنید.",
      no_ping: "بدون پینگ",
      up_for: "فعال",
      preset: "پیش‌فرض",
      preset_backpack: "بک‌پک",
      theme_night: "شب",
      theme_dawn: "سپیده‌دم",
      server_strip: "سرور",
      download: "دانلود",
      upload: "آپلود",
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
      password_mismatch: "رمزها با هم یکی نیستند",
      status: "وضعیت",
      mbps: "مگابیت بر ثانیه",
      offline: "آفلاین",
      options: "گزینه‌ها",
      empty_off: "خالی = خاموش",
      no_installer_link: "لینک دانلود برای این نسخه نیست",
      poll_timeout: "زمان تست تمام شد؛ دوباره تلاش کن",
      update_agents_queued: "به‌روزرسانی ایجنت‌ها در صف رفت: {n} سرور",
      rotate_note: "برای گرفتن کلید تازه، ایجنت را روی سرور دوباره نصب کن.",
      delete_server_confirm: "سرور {name} و همه تونل‌هایش حذف می‌شوند. ادامه می‌دهی؟",
      entry_exit_same: "ورودی و خروجی باید دو سرور متفاوت باشند",
      revoke: "لغو",
      current_session: "این نشست",
      backup_contents: "پشتیبان شامل سرورها، تونل‌ها و تنظیمات است؛ توکن تلگرام در آن نیست.",
      backup_pass_hint: "گذرواژه دست‌کم ۱۲ نویسه",
      tg_token_keep: "خالی بماند یعنی همان قبلی",
      cpu_load: "بار پردازنده",
      cpu_load_hint: "کمتر یعنی سرور خالی‌تر است",
      cpu_busy: "پردازنده شلوغ است",
      version_old: "نسخه قدیمی دارد",
      no_server_online: "هیچ سروری آنلاین نیست؛ آمار قدیمی است",
      second: "ثانیه",
      minute: "دقیقه",
      hour: "ساعت",
      day: "روز",
      kind_server: "سرور",
      kind_tunnel: "تونل",
      kind_panel: "پنل",
      kind_auth: "ورود",
      level_info: "اطلاع",
      level_warn: "هشدار",
      level_error: "خطا",
      servers_online: "سرور آنلاین",
      streams_label: "استریم‌ها",
      streams_attention: "نیاز به توجه",
      streams_full: "پر شده",
      smart_title: "مسیر هوشمند",
      smart_active: "فعال روی",
      smart_all_bad: "همه مسیرها خراب‌اند",
      smart_candidates: "نامزدها",
      smart_reason: "دلیل تغییر",
      quota_warn_80: "نزدیک به سهمیه است",
      quota_warn_full: "سهمیه تمام شد",
      period_today: "امروز",
      period_7d: "۷ روز گذشته",
      period_30d: "۳۰ روز گذشته",
      period_total: "کل",
      usage_per_server: "به‌تفکیک سرور خروجی",
      mimicry_hint: "تونل خودش را شبیه ترافیک معمولی نشان می‌دهد؛ وقتی فیلتر سخت‌گیر است کمک می‌کند.",
      sealed_quic_hint: "بسته‌های QUIC را مخفی می‌کند تا شبیه QUIC معمولی نباشد.",
      rotate_seconds_hint: "هر چند ثانیه ظاهر تونل عوض شود (۰ = خاموش).",
      time_key_seconds_hint: "کلید استتار هر چند ثانیه از روی ساعت عوض شود (۰ = خاموش).",
      smart_group_hint: "تونل‌هایی که یک گروه‌اند و پنل سریع‌ترینشان را انتخاب می‌کند؛ خالی یعنی گروه ندارد.",
      duplicate_hint: "بسته‌های کوچک هم‌زمان از دو مسیر فرستاده شوند (فقط برای بازی/مرور؛ ۰ = خاموش).",
      restart_every_hint: "تونل هر چند دقیقه خودکار ری‌استارت شود (۰ = هرگز).",
      health_probe_hint: "هر ۱۵ ثانیه یک اتصال آزمایشی بزند تا سلامت تونل معلوم شود.",
      speedtest_hint: "اجازه بده از روی این تونل تست سرعت گرفته شود.",
      tls_mode_hint: "نوع گواهی: خودامضا (پیش‌فرض) / Let's Encrypt / گواهی خودت.",
      tls_self: "خودامضا (پیش‌فرض)",
      tls_le: "Let's Encrypt",
      tls_own: "گواهی خودت",
      link_auto: "خودکار",
      link_tcp: "TCP",
      link_kcp: "KCP",
      link_wss: "WSS",
      link_quic: "QUIC",
      diag_running: "در حال تشخیص…",
      diag_title: "نتیجه تشخیص",
      diag_no_problems: "مشکلی پیدا نشد؛ همه تونل‌ها سالم‌اند.",
      diag_all: "همه تونل‌های این ایجنت",
      diag_carrier_ok: "حامل وصل است",
      diag_carrier_down: "حامل قطع است",
      diag_fix_restart: "تونل را ری‌استارت کن؛ اگر درست نشد ترنسپورت را عوض کن.",
      diag_port_listening: "پورت {port} گوش می‌دهد",
      diag_port_not_listening: "پورت {port} گوش نمی‌دهد",
      diag_fix_port: "بررسی کن سرویس مقصد روی سرور ورودی بالاست.",
      diag_no_backend: "مقصد زنده‌ای برای این پورت نیست",
      diag_fix_backend: "بررسی کن سرویس مقصد روی سرور خروجی بالاست.",
      diag_last_error: "آخرین خطای حامل",
      diag_probe_ok: "پایش سالم است",
      diag_probe_fail: "پایش ناموفق است",
      diag_fix_probe: "حامل برقرار است ولی پایش جواب نمی‌دهد؛ ترنسپورت یا مقصد را بررسی کن.",
      diag_cause_label: "علت",
      diag_fix_label: "راه‌حل",
      diag_offline: "سرور {name} آفلاین است و بررسی نشد.",
      diag_cause_nobackend: "روی سرور خروجی برای یک پورت عبور، مقصد زنده‌ای نیست",
      diag_fix_nobackend: "بررسی کن سرویس مقصد روی سرور خروجی بالاست و آدرس مقصد در تونل درست است.",
      diag_cause_notlistening: "یک پورت عبور روی ورودی گوش نمی‌دهد",
      diag_fix_notlistening: "بررسی کن ایجنت ورودی بالاست و سرویس دیگری همان پورت را نگرفته است.",
      diag_cause_probefail: "حامل وصل است ولی پایش سراسری از داخل تونل جواب نمی‌دهد",
      diag_fix_probefail: "مسیر بین دو سرور و مقصد روی خروجی را بررسی کن؛ ترنسپورت دیگری را هم امتحان کن.",
      diag_cause_carrierfail: "حامل مدام در برقراری قطع می‌شود",
      diag_fix_carrierfail: "بررسی کن پورت حامل بین سرورها در دسترس است و ایجنت مقابل آنلاین است؛ ترنسپورت جایگزین را امتحان کن.",
      diag_cause_healthy: "مشکلی پیدا نشد؛ حامل وصل است و پورت‌ها گوش می‌دهند",
      diag_fix_healthy: "نیازی به اقدام نیست",
      diag_cause_empty: "ایجنت خروجی تشخیصی برنگرداند",
      diag_fix_empty: "دوباره تشخیص را اجرا کن؛ اگر خالی ماند، آنلاین بودن ایجنت را بررسی کن.",
      diag_cause_unknown: "خروجی تشخیص نیاز به بررسی انسانی دارد",
      diag_fix_unknown: "خروجی کامل پایین را بخوان و بررسی‌های سلامت تونل را چک کن.",
      usage_reset: "پاک کردن آمار مصرف",
      usage_reset_confirm: "آمار مصرف پاک می‌شود؛ تونل‌ها و سرورها دست نمی‌خورند.",
      usage_reset_done: "آمار مصرف پاک شد",
      swap_entry_exit: "جابه‌جا کردن ورودی و خروجی",
      move_note: "تغییر سرورها تونل را روی سرورهای جدید ری‌استارت می‌کند.",
      move_up: "بالا",
      move_down: "پایین",
      health_title: "سلامت تونل‌ها",
      health_all_ok: "همه بررسی‌ها سالم‌اند",
      health_refresh: "به‌روزرسانی سلامت",
      hc_config: "پیکربندی",
      hc_entry_agent: "ایجنت ورودی",
      hc_exit_agent: "ایجنت خروجی",
      hc_entry_tunnel: "تونل ورودی",
      hc_exit_tunnel: "تونل خروجی",
      hc_probe: "پایش",
      hc_listeners: "پورت‌های شنود",
      hc_backends: "مقصدها",
      hc_fix_agent: "ایجنت را روی سرور ری‌استارت کن.",
      hc_fix_tunnel: "تونل را ری‌استارت کن.",
      hc_fix_probe: "حامل برقرار است ولی پایش جواب نمی‌دهد؛ ترنسپورت یا مقصد را بررسی کن.",
      hc_fix_listeners: "بررسی کن سرویس مقصد روی سرور ورودی بالاست.",
      hc_fix_backends: "بررسی کن سرویس مقصد روی سرور خروجی بالاست.",
      hc_fix_config: "تنظیمات تونل را اصلاح کن.",
      bench_title: "مقایسه ترنسپورت‌ها",
      bench_lead: "هر ترنسپورت را روی همین تونل تست می‌کند و سریع‌ترین را نشان می‌دهد. در پایان تست، تونل به ترنسپورت قبلی برمی‌گردد.",
      bench_start: "شروع مقایسه",
      bench_cancel: "لغو",
      bench_running: "در حال تست",
      bench_use: "استفاده از این ترنسپورت",
      bench_best: "بهترین",
      bench_no_data: "هنوز مقایسه‌ای انجام نشده است.",
      bench_cancelled: "مقایسه لغو شد.",
      preset_quick: "سریع",
      preset_standard: "استاندارد",
      preset_max: "کامل",
      preset_custom: "دلخواه",
      st_stop: "توقف",
      st_cancelled: "تست لغو شد.",
      wait_connecting: "در حال وصل‌شدن تونل…",
      wait_failed: "تونل وصل نشد.",
      wait_up: "تونل وصل شد.",
      rollback: "برگرداندن",
      rollback_keep: "بماند همین‌طور",
      rollback_done: "به تنظیمات قبلی برگشت.",
      rollback_create_msg: "تونل ساخته شد ولی در ۳۰ ثانیه وصل نشد.",
      rollback_edit_msg: "تونل ویرایش شد ولی در ۳۰ ثانیه برنگشت.",
      view_cards: "کارت‌ها",
      view_rows: "ردیف‌ها",
      low_power: "کم‌مصرف",
      low_power_hint: "به‌روزرسانی خودکار خاموش می‌شود؛ با دکمه به‌روزرسانی تازه کن.",
      session_expired: "نشست تمام شده؛ دوباره وارد شو",
      boot_retry: "تلاش دوباره",
      lt_tcp: "تأخیر TCP",
      ms_word: "میلی‌ثانیه",
      streams_word: "رشته",
      lt_icmp: "تأخیر ICMP",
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
      nav_servers: "Servers",
      nav_tunnels: "Tunnels",
      nav_usage: "Usage",
      nav_networks: "Networks",
      nav_speedtest: "Speed test",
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
      last_22: "in the last 22 measurements",
      history: "History",
      restart_all: "Restart all",
      ov_lead: "Panel at a glance.",
      ov_traffic: "Traffic today",
      manage_lead: "Servers, networks, usage and panel settings.",
      terminal_lead: "Panel and agent events, newest first.",
      no_limit: "0 is no limit.",
      quota_gb: "Quota (GB)",
      rate_mbps: "Rate limit (Mbps)",
      quota_hint: "0 means no quota. Passing the quota turns the tunnel off automatically.",
      speedtest: "Speed test",
      start_test: "Start test",
      speedtest_page_lead: "The test runs through the real tunnel: several encrypted streams to the exit sink.",
      streams: "Streams",
      seconds: "Seconds",
      best: "Best",
      p95: "95th percentile",
      recommend: "Recommendation",
      linktest: "Link test",
      linktest_lead: "Measures RTT and loss between two servers and suggests a carrier.",
      no_networks: "No private networks yet.",
      new_network: "New network",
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
      palette_hint: "Go to a section or tunnel… (Ctrl+K or the search button)",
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
      all_tunnels: "All tunnels",
      loading: "Loading…",
      no_data: "No data",
      diagnose: "Diagnose",
      diagnose_lead: "Runs health checks through the agents and shows the result on this page.",
      diagnose_started: "Diagnosis requested",
      loss: "Packet loss",
      tunnel: "Tunnel",
      server: "Server",
      filter: "Filter",
      updates: "Updates",
      updates_lead: "Current panel and agent versions. Update by running the install script again.",
      version_label: "Version",
      download_again: "Download again",
      servers_total: "Servers",
      online: "online",
      tunnels_up: "tunnels up",
      traffic_24h: "Traffic, last 24h",
      tunnels: "Tunnels",
      no_tunnels: "No tunnels yet.",
      name: "Name",
      transport: "Carrier",
      rtt: "RTT",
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
      problems: "problem",
      down_reason: "Down reason",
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
      accent: "Accent",
      all_ok: "All healthy",
      empty_servers_title: "No servers yet",
      empty_servers_lead: "Add two servers — one entry (Iran) and one exit (abroad) — then build your first tunnel.",
      view_all: "View all",
      total: "Total",
      expires: "The install token is short-lived; run it on the server soon.",
      no_ping: "No ping",
      up_for: "up",
      preset: "Preset",
      preset_backpack: "BackPack",
      theme_night: "Night",
      theme_dawn: "Dawn",
      server_strip: "SERVER",
      download: "Download",
      upload: "Upload",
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
      password_mismatch: "Passwords do not match",
      status: "Status",
      mbps: "Mbps",
      offline: "Offline",
      options: "Options",
      empty_off: "empty = off",
      no_installer_link: "There is no download link for this version",
      poll_timeout: "The test timed out; try again",
      update_agents_queued: "Agent updates queued: {n} servers",
      rotate_note: "Reinstall the agent on the server to pick up the new secret.",
      delete_server_confirm: "Server {name} and all its tunnels will be deleted. Continue?",
      entry_exit_same: "Entry and exit must be two different servers",
      revoke: "Revoke",
      current_session: "This session",
      backup_contents: "The backup holds servers, tunnels and settings; the Telegram token is not in it.",
      backup_pass_hint: "Passphrase, at least 12 characters",
      tg_token_keep: "Leave empty to keep the current one",
      cpu_load: "CPU load",
      cpu_load_hint: "lower means the server is idler",
      cpu_busy: "CPU is busy",
      version_old: "has an old version",
      no_server_online: "No server is online; the numbers are stale",
      second: "second",
      minute: "minute",
      hour: "hour",
      day: "day",
      kind_server: "Server",
      kind_tunnel: "Tunnel",
      kind_panel: "Panel",
      kind_auth: "Login",
      level_info: "Info",
      level_warn: "Warning",
      level_error: "Error",
      servers_online: "servers online",
      streams_label: "Streams",
      streams_attention: "Needs attention",
      streams_full: "Full",
      smart_title: "Smart Path",
      smart_active: "Active on",
      smart_all_bad: "All paths are down",
      smart_candidates: "Candidates",
      smart_reason: "Switch reason",
      quota_warn_80: "Near quota",
      quota_warn_full: "Quota used up",
      period_today: "Today",
      period_7d: "Last 7 days",
      period_30d: "Last 30 days",
      period_total: "All time",
      usage_per_server: "Per exit server",
      mimicry_hint: "The tunnel pretends to be ordinary traffic; it helps when the filter is strict.",
      sealed_quic_hint: "Hides QUIC packets so they do not look like plain QUIC.",
      rotate_seconds_hint: "How often the tunnel disguise changes, in seconds (0 = off).",
      time_key_seconds_hint: "How often the disguise key changes from the clock, in seconds (0 = off).",
      smart_group_hint: "Tunnels in one group; the panel picks the fastest for new connections. Empty means no group.",
      duplicate_hint: "Send small packets over two paths at once (only for gaming/browsing; 0 = off).",
      restart_every_hint: "Restart the tunnel automatically every so many minutes (0 = never).",
      health_probe_hint: "Send a test connection every 15 seconds so the tunnel health is known.",
      speedtest_hint: "Allow speed tests to run over this tunnel.",
      tls_mode_hint: "Certificate type: self-signed (default) / Let's Encrypt / your own.",
      tls_self: "Self-signed (default)",
      tls_le: "Let's Encrypt",
      tls_own: "Your own certificate",
      link_auto: "Auto",
      link_tcp: "TCP",
      link_kcp: "KCP",
      link_wss: "WSS",
      link_quic: "QUIC",
      diag_running: "Diagnosing…",
      diag_title: "Diagnosis result",
      diag_no_problems: "No problems found; all tunnels are healthy.",
      diag_all: "All tunnels on this agent",
      diag_carrier_ok: "Carrier is connected",
      diag_carrier_down: "Carrier is down",
      diag_fix_restart: "Restart the tunnel; if it does not help, change the carrier.",
      diag_port_listening: "Port {port} is listening",
      diag_port_not_listening: "Port {port} is not listening",
      diag_fix_port: "Check that the destination service is up on the entry server.",
      diag_no_backend: "No live backend for this port",
      diag_fix_backend: "Check that the destination service is up on the exit server.",
      diag_last_error: "Last carrier error",
      diag_probe_ok: "Probe is healthy",
      diag_probe_fail: "Probe is failing",
      diag_fix_probe: "The carrier is up but the probe gets no answer; check the carrier or the destination.",
      diag_cause_label: "Cause",
      diag_fix_label: "Fix",
      diag_offline: "Server {name} is offline and was not checked.",
      diag_cause_nobackend: "The exit has no live backend for a forwarded port",
      diag_fix_nobackend: "Check that the backend service is running on the exit server and that the backend host:port in the tunnel is right.",
      diag_cause_notlistening: "A forwarded port is not listening on the entry",
      diag_fix_notlistening: "Check that the entry agent is running and that no other service already uses the port.",
      diag_cause_probefail: "The carrier is up but the end-to-end probe through the tunnel fails",
      diag_fix_probefail: "Check the path between the two servers and the backend on the exit; try another transport in the tunnel settings.",
      diag_cause_carrierfail: "The carrier keeps failing to establish",
      diag_fix_carrierfail: "Check that the carrier port is reachable between the servers and that the peer agent is online; try a fallback transport.",
      diag_cause_healthy: "No problem found: the carrier is established and the ports are listening",
      diag_fix_healthy: "No action needed",
      diag_cause_empty: "The agent returned no diagnose output",
      diag_fix_empty: "Run the diagnose again; if it stays empty, check that the agent is online.",
      diag_cause_unknown: "The diagnose output needs a human look",
      diag_fix_unknown: "Read the full output below and check the tunnel's health checks.",
      usage_reset: "Reset usage",
      usage_reset_confirm: "Usage statistics will be cleared; tunnels and servers are not affected.",
      usage_reset_done: "Usage statistics cleared",
      swap_entry_exit: "Swap entry and exit",
      move_note: "Changing the servers restarts the tunnel on the new servers.",
      move_up: "Move up",
      move_down: "Move down",
      health_title: "Tunnel health",
      health_all_ok: "All checks are healthy",
      health_refresh: "Refresh health",
      hc_config: "Config",
      hc_entry_agent: "Entry agent",
      hc_exit_agent: "Exit agent",
      hc_entry_tunnel: "Entry tunnel",
      hc_exit_tunnel: "Exit tunnel",
      hc_probe: "Probe",
      hc_listeners: "Listeners",
      hc_backends: "Backends",
      hc_fix_agent: "Restart the agent on the server.",
      hc_fix_tunnel: "Restart the tunnel.",
      hc_fix_probe: "The carrier is up but the probe gets no answer; check the carrier or the destination.",
      hc_fix_listeners: "Check that the destination service is up on the entry server.",
      hc_fix_backends: "Check that the destination service is up on the exit server.",
      hc_fix_config: "Fix the tunnel settings.",
      bench_title: "Compare carriers",
      bench_lead: "Tests every carrier on this tunnel and shows the fastest. When the test ends, the tunnel goes back to its previous carrier.",
      bench_start: "Start comparison",
      bench_cancel: "Cancel",
      bench_running: "Testing",
      bench_use: "Use this carrier",
      bench_best: "Best",
      bench_no_data: "No comparison has run yet.",
      bench_cancelled: "Comparison cancelled.",
      preset_quick: "Quick",
      preset_standard: "Standard",
      preset_max: "Full",
      preset_custom: "Custom",
      st_stop: "Stop",
      st_cancelled: "Test cancelled.",
      wait_connecting: "Waiting for the tunnel to connect…",
      wait_failed: "The tunnel did not connect.",
      wait_up: "Tunnel is up.",
      rollback: "Roll back",
      rollback_keep: "Keep it as is",
      rollback_done: "Restored the previous settings.",
      rollback_create_msg: "The tunnel was created but did not connect within 30 seconds.",
      rollback_edit_msg: "The tunnel was edited but did not come back within 30 seconds.",
      view_cards: "Cards",
      view_rows: "Rows",
      low_power: "Low power",
      low_power_hint: "Automatic refresh turns off; refresh with the button.",
      session_expired: "Session expired; sign in again",
      boot_retry: "Try again",
      lt_tcp: "TCP latency",
      ms_word: "ms",
      streams_word: "streams",
      lt_icmp: "ICMP latency",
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
    // A1: paint() must not rebuild the view while the user is typing in a
    // form, while a modal is open, or while a test is running.
    formDirty: false,
    testing: false,
    lowPower: localStorage.getItem("g7x.lowpower") === "1",
    openTunnel: null, // deep link #/tunnels/<id>: open this edit dialog once
    lastSpeedtest: null, // persistent speedtest result (survives SSE paints)
    diagResults: null, // persistent diagnose results (Overview)
    diagOffline: [], // servers skipped by the last diagnose (were offline)
    diagRunning: false,
    healthCache: null,
    healthAt: 0,
    serversView: localStorage.getItem("g7x.serversView") || "cards",
    autorun: false, // Test view: auto-start the test once on arrival (B4)
    _spToken: null, // speedtest cancel token {cancelled}
    _benchToken: null, // benchmark cancel token {cancelled}
    _sessExpired: false,
  };
  try {
    const saved = JSON.parse(localStorage.getItem("g7x.lastSpeedtest") || "null");
    if (saved && saved.tunnelId) S.lastSpeedtest = saved;
  } catch { /* ignore */ }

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
    if (sec < 60) return sec + " " + t("second");
    const m = Math.floor(sec / 60);
    if (m < 60) return m + " " + t("minute");
    const h = Math.floor(m / 60);
    if (h < 48) return h + " " + t("hour") + (m % 60 ? " " + (m % 60) + " " + t("minute") : "");
    return Math.floor(h / 24) + " " + t("day") + (h % 24 ? " " + (h % 24) + " " + t("hour") : "");
  }

  // Bytes per second, e.g. "1.2 MB/s" (D1 live throughput).
  function rateStr(v) { return bytes(v) + "/s"; }

  // Hash routing (D9): #/overview, #/test, #/tunnels, #/tunnels/<id>, #/terminal, #/manage.
  function curHash() {
    try { return (typeof window !== "undefined" && window.location && window.location.hash) || ""; }
    catch (e) { return ""; }
  }
  function syncHash() {
    try {
      if (typeof window === "undefined" || !window.history || !window.history.replaceState) return;
      const h = S.view === "tunnels" && S.openTunnel ? `#/tunnels/${S.openTunnel}` : `#/${S.view}`;
      if (S._lastHash !== h) { S._lastHash = h; window.history.replaceState(null, "", h); }
    } catch (e) { /* ignore */ }
  }
  function applyHash() {
    const m = curHash().match(/^#\/(overview|test|tunnels|terminal|manage)(?:\/([\w-]+))?$/);
    if (!m) return false;
    S.view = m[1];
    S.openTunnel = (m[1] === "tunnels" && m[2]) ? m[2] : null;
    return true;
  }

  // Language switch (B4/D9): toggle fa<->en, persist, re-render the app.
  async function setLang(lang) {
    if (lang !== "fa" && lang !== "en") return;
    S.lang = lang;
    localStorage.setItem("g7x.lang", lang);
    applyDir();
    try { await api("PUT", "/api/settings", { language: lang }); } catch { /* best effort */ }
    if (S.csrf) await renderApp();
    else renderLogin();
  }
  function langSwitchHTML() {
    return `<div class="lang-switch" role="group" aria-label="${esc(t("language"))}">
      <button type="button" data-lang="fa" class="${S.lang === "fa" ? "on" : ""}">فارسی</button>
      <button type="button" data-lang="en" class="${S.lang === "en" ? "on" : ""}">English</button>
    </div>`;
  }
  function wireLangSwitch(root) {
    if (!root) return;
    root.querySelectorAll("[data-lang]").forEach((b) => {
      b.addEventListener("click", () => {
        if (b.dataset.lang === S.lang) return;
        S.lang = b.dataset.lang;
        localStorage.setItem("g7x.lang", S.lang);
        applyDir();
        // Re-render whichever auth screen is showing.
        if (document.getElementById("setup-form")) renderSetup();
        else if (document.getElementById("login-form")) renderLogin();
      });
    });
  }

  // Low-power mode (D9): stop the SSE stream; the user refreshes by hand.
  function setLowPower(on) {
    S.lowPower = !!on;
    localStorage.setItem("g7x.lowpower", S.lowPower ? "1" : "0");
    if (S.lowPower) {
      if (S.es) { try { S.es.close(); } catch { /* ignore */ } S.es = null; }
    } else {
      startStream();
    }
    const rb = document.getElementById("refresh-btn");
    if (rb) rb.hidden = !S.lowPower;
    const lp = document.getElementById("lowpower-toggle");
    if (lp) lp.checked = S.lowPower;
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
    search: _ic('<circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/>'),
    refresh: _ic('<path d="M20 12a8 8 0 1 1-2.3-5.6"/><path d="M20 3v5h-5"/>'),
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
    const lp = document.getElementById("lowpower-toggle");
    if (lp) lp.checked = S.lowPower;
    const rb = document.getElementById("refresh-btn");
    if (rb) rb.hidden = !S.lowPower;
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
    const lp = root.querySelector("#lowpower-toggle");
    if (lp) lp.addEventListener("change", () => setLowPower(lp.checked));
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


  // ---- Persian render helpers (B1): never show raw English to the user --
  function pfLabel(name) {
    return { config: t("hc_config"), "entry.online": t("entry"), "exit.online": t("exit"), ports: t("forwards") }[name] || name;
  }
  function translateValidateProblem(p) {
    const m = (re) => p.match(re);
    let x;
    if (p === "tunnel has no name") return "تونل نام ندارد";
    if (p === "tunnel needs both an entry and an exit server") return "تونل به سرور ورودی و خروجی نیاز دارد";
    if (p === "entry and exit are the same server") return t("entry_exit_same");
    if ((x = m(/^transport "(.+)" is not implemented in this build$/))) return `ترنسپورت ${x[1]} در این نسخه نیست`;
    if ((x = m(/^transport "(.+)" only works in the direct direction$/))) return `ترنسپورت ${x[1]} فقط در حالت مستقیم کار می‌کند`;
    if (p === "carrier port must be between 1 and 65535") return "پورت حامل باید بین ۱ تا ۶۵۵۳۵ باشد";
    if (p === "tunnel has no forwarded ports") return "تونل هیچ پورت عبوری ندارد";
    if ((x = m(/^forward (\d+): listen port out of range$/))) return `پورت ${x[1]}: پورت شنود خارج از بازه است`;
    if ((x = m(/^forward (\d+) uses the carrier port (\d+)$/))) return `پورت ${x[1]}: همان پورت حامل (${x[2]}) است`;
    if ((x = m(/^forward (\d+) repeats port (\d+) already used by forward (\d+)$/))) return `پورت ${x[1]}: پورت ${x[2]} تکراری است`;
    if ((x = m(/^forward (\d+) has no backend$/))) return `پورت ${x[1]}: مقصد ندارد`;
    if ((x = m(/^forward (\d+) backend "(.+)" is not host:port$/))) return `پورت ${x[1]}: مقصد ${x[2]} به شکل میزبان:پورت نیست`;
    if ((x = m(/^forward (\d+) proxy protocol must be v1, v2 or empty$/))) return `پورت ${x[1]}: پروتکل پروکسی باید v1 یا v2 باشد`;
    if ((x = m(/^forward (\d+) protocol "(.+)" is not tcp\/udp\/both$/))) return `پورت ${x[1]}: پروتکل ${x[2]} باید tcp یا udp یا both باشد`;
    if (p.startsWith("encryption is disabled")) return "رمزگذاری خاموش است (ترافیک در مسیر خواناست)";
    return "مشکل در پیکربندی";
  }
  function pfDetail(name, detail, ok) {
    let d = String(detail || "");
    if (name === "config") {
      if (ok) return "پیکربندی درست است";
      return d.split(";").map((x) => translateValidateProblem(x.trim())).filter(Boolean).join("؛ ");
    }
    if (name === "entry.online" || name === "exit.online") {
      if (ok) return `${d} — ${t("online")}`;
      const m = d.match(/^(.*) is offline$/);
      return m ? `${m[1]} ${t("offline")} است` : (d === "unknown server" ? "سرور ناشناخته" : `${d}`);
    }
    if (name === "ports") {
      if (ok) return "پورت‌ها آزادند";
      const parts = d.split(";").map((x) => {
        let m;
        if ((m = x.match(/carrier port (\d+) is already used by tunnel "([^"]+)" on the same server/))) return `پورت حامل ${m[1]} را تونل «${m[2]}» روی همین سرور گرفته است`;
        if ((m = x.match(/entry port (\d+) is already used by tunnel "([^"]+)" \(use a Smart group to share ports\)/))) return `پورت ورودی ${m[1]} را تونل «${m[2]}» گرفته است (برای اشتراک پورت، گروه هوشمند بساز)`;
        return "پورت درگیر است";
      });
      return parts.join("؛ ");
    }
    return d;
  }
  // Preflight checks (from /api/tunnels/preflight) as Persian lines.
  function renderPreflight(checks) {
    const list = Array.isArray(checks) ? checks : [];
    return list.map((c) => `${c.ok ? "✓" : "✗"} ${pfLabel(c.name)}: ${pfDetail(c.name, c.detail, c.ok)}`).join("\n");
  }

  // Link-test reasons from Go (internal/linktest), mapped to Persian.
  const LINKTEST_REASONS = {
    "TCP works but jitter is high; KCP with FEC smooths it": "TCP وصل می‌شود ولی نوسان تأخیر زیاد است؛ KCP با FEC آن را هموار می‌کند",
    "TCP reaches the peer with low loss; simplest and fastest carrier": "TCP با افت کم به مقصد می‌رسد؛ ساده‌ترین و سریع‌ترین حامل است",
    "TCP has noticeable loss; KCP with FEC recovers better than plain TCP": "TCP افت محسوسی دارد؛ KCP با FEC بهتر از TCP ساده جبران می‌کند",
    "TCP is blocked; ICMP works but is jittery, so XDI needs a larger buffer": "TCP بسته است؛ ICMP جواب می‌دهد ولی نوسان دارد، پس XDI به بافر بزرگ‌تر نیاز دارد",
    "TCP is blocked but ICMP answers; the ICMP carrier is the way through": "TCP بسته است ولی ICMP جواب می‌دهد؛ حامل ICMP راه عبور است",
    "plain TCP is degraded; a WebSocket carrier over 443 has the best chance": "TCP ساده ضعیف است؛ حامل WebSocket روی ۴۴۳ بیشترین شانس را دارد",
    "neither TCP nor ICMP answered; let auto fail over between carriers": "نه TCP جواب داد نه ICMP؛ بگذار «خودکار» بین حامل‌ها جابه‌جا شود",
  };
  function renderLinktest(lt) {
    if (!lt) return "";
    const rec = String(lt.recommend || "auto").toUpperCase();
    const rtt = lt.tcp_rtt_ms ? `${Number(lt.tcp_rtt_ms).toFixed(0)} ${t("ms_word")}` : "—";
    const loss = lt.tcp_loss_pct != null ? `${Number(lt.tcp_loss_pct).toFixed(1)}٪` : "—";
    const icmp = lt.icmp_ok && lt.icmp_rtt_ms ? `${Number(lt.icmp_rtt_ms).toFixed(0)} ${t("ms_word")}` : "—";
    return `<p><strong>${esc(t("recommend"))}:</strong> <span dir="ltr">${esc(rec)}</span> — ${esc(LINKTEST_REASONS[lt.reason] || "پیشنهاد بر اساس اندازه‌گیری لینک")}</p>
      <p class="hint">${esc(t("lt_tcp"))}: ${esc(rtt)} · ${esc(t("loss"))}: ${esc(loss)} · ${esc(t("lt_icmp"))}: ${esc(icmp)}</p>`;
  }

  // Diagnose cause/fix from GET /api/commands/{id} (diagnoseSummary in Go):
  // exact English strings -> i18n keys. A cause with no mapping falls back
  // to the English text after a Persian label (same policy as the line
  // parser below: arbitrary server text cannot be translated).
  const DIAG_CAUSES = {
    "the exit has no live backend for a forwarded port": { cause: "diag_cause_nobackend", fix: "diag_fix_nobackend" },
    "a forwarded port is not listening on the entry": { cause: "diag_cause_notlistening", fix: "diag_fix_notlistening" },
    "the carrier is up but the end-to-end probe through the tunnel fails": { cause: "diag_cause_probefail", fix: "diag_fix_probefail" },
    "the carrier keeps failing to establish": { cause: "diag_cause_carrierfail", fix: "diag_fix_carrierfail" },
    "no problem found: the carrier is established and the ports are listening": { cause: "diag_cause_healthy", fix: "diag_fix_healthy", ok: true },
    "the agent returned no diagnose output": { cause: "diag_cause_empty", fix: "diag_fix_empty" },
    "the diagnose output needs a human look": { cause: "diag_cause_unknown", fix: "diag_fix_unknown" },
  };

  // Diagnose: when a polled command result carries diagnosis.cause/fix,
  // render those INSTEAD of parsing the agent text lines (A3). Without a
  // diagnosis, fall back to the line parser as before.
  function renderDiagnose(results) {
    let bad = 0;
    const blocks = (results || []).map((r) => {
      if (r.diagnosis && (r.diagnosis.cause || r.diagnosis.fix)) {
        const map = DIAG_CAUSES[String(r.diagnosis.cause || "")];
        const ok = !!(map && map.ok);
        if (!ok) bad++;
        const causeText = map ? t(map.cause) : `${t("diag_cause_label")}: ${r.diagnosis.cause || ""}`;
        const fixText = map ? t(map.fix) : (r.diagnosis.fix ? `${t("diag_fix_label")}: ${r.diagnosis.fix}` : "");
        // The "needs a human look" fix says to read the full output, so
        // keep the raw agent lines below it.
        let extra = "";
        if (map && map.cause === "diag_cause_unknown" && r.text) {
          extra = `<br><span class="hint">${String(r.text).split("\n").map((l) => esc(l.trim())).filter(Boolean).join("<br>")}</span>`;
        }
        return `<h4>${esc(r.server)}</h4><ul class="events"><li>${ok ? "✓" : "✗"} ${esc(causeText)}${fixText ? `<br><span class="hint">${esc(fixText)}</span>` : ""}${extra}</li></ul>`;
      }
      const lines = String(r.text || "").split("\n").map((l) => l.trim()).filter(Boolean);
      const items = lines.map((ln) => {
        let m;
        if ((m = ln.match(/^tunnel (\S+) \([^,]+, role (\S+), transport (\S+)\): (.+)$/))) {
          const ok = /carrier established/.test(m[4]);
          if (!ok) bad++;
          return { ok, text: `${m[1]} (${m[3]}): ${ok ? t("diag_carrier_ok") : t("diag_carrier_down")}`, fix: ok ? "" : t("diag_fix_restart") };
        }
        if ((m = ln.match(/^port (\d+)\/(\S+): (.+)$/))) {
          const st = m[3].trim();
          if (st === "listening" || st === "udp") return { ok: true, text: t("diag_port_listening").replace("{port}", m[1]) };
          if (st === "not listening") { bad++; return { ok: false, text: t("diag_port_not_listening").replace("{port}", m[1]), fix: t("diag_fix_port") }; }
          if (st === "no live backend") { bad++; return { ok: false, text: t("diag_no_backend"), fix: t("diag_fix_backend") }; }
          return { ok: true, text: `${t("diag_port_listening").replace("{port}", m[1])} — ${st}` };
        }
        if ((m = ln.match(/^last carrier error: (.+)$/))) { bad++; return { ok: false, text: `${t("diag_last_error")}: ${m[1]}`, fix: t("diag_fix_restart") }; }
        if ((m = ln.match(/^probe: ([\d.]+) ms, loss ([\d.]+)%$/))) return { ok: true, text: `${t("diag_probe_ok")}: ${m[1]} ${t("ms_word")}، ${t("loss")} ${m[2]}٪` };
        if (/^probe: failing$/.test(ln)) { bad++; return { ok: false, text: t("diag_probe_fail"), fix: t("diag_fix_probe") }; }
        if (/^all tunnels on this agent$/.test(ln)) return { ok: true, text: t("diag_all") };
        return { ok: true, text: ln };
      });
      return `<h4>${esc(r.server)}</h4><ul class="events">${items.map((it) => `<li>${it.ok ? "✓" : "✗"} ${esc(it.text)}${it.fix ? `<br><span class="hint">${esc(it.fix)}</span>` : ""}</li>`).join("")}</ul>`;
    }).join("");
    return { html: blocks, bad };
  }

  // Health (GET /api/health): checks with plain-Persian reasons from the API.
  async function loadHealth(force) {
    const now = Date.now();
    if (!force && S.healthCache && now - S.healthAt < 60000) return S.healthCache;
    try {
      S.healthCache = (await api("GET", "/api/health")) || {};
    } catch (e) { S.healthCache = { error: e.message }; }
    S.healthAt = now;
    return S.healthCache;
  }
  function healthCheckFa(name) {
    return { config: t("hc_config"), "entry.agent": t("hc_entry_agent"), "exit.agent": t("hc_exit_agent"), "entry.tunnel": t("hc_entry_tunnel"), "exit.tunnel": t("hc_exit_tunnel"), probe: t("hc_probe"), listeners: t("hc_listeners"), backends: t("hc_backends") }[name] || name;
  }
  function healthFix(name) {
    return { config: t("hc_fix_config"), "entry.agent": t("hc_fix_agent"), "exit.agent": t("hc_fix_agent"), "entry.tunnel": t("hc_fix_tunnel"), "exit.tunnel": t("hc_fix_tunnel"), probe: t("hc_fix_probe"), listeners: t("hc_fix_listeners"), backends: t("hc_fix_backends") }[name] || "";
  }
  function renderHealth(h) {
    if (!h) return "";
    if (h.error) return `<p class="err">${esc(h.error)}</p>`;
    const rows = [];
    ((h.tunnels) || []).forEach((th) => {
      const checks = ((th.health && th.health.checks) || []).filter((c) => !c.ok);
      const reasons = (th.health && th.health.reasons) || [];
      checks.forEach((c, i) => rows.push({ tunnel: th.name, check: healthCheckFa(c.name), reason: reasons[i] || "", fix: healthFix(c.name) }));
    });
    if (!rows.length) return `<p class="hint">${esc(t("health_all_ok"))}</p>`;
    return `<ul class="events">${rows.map((r) => `<li>✗ <strong>${esc(r.tunnel)}</strong>: ${esc(r.check)}${r.reason ? ` — ${esc(r.reason)}` : ""}${r.fix ? `<br><span class="hint">${esc(r.fix)}</span>` : ""}</li>`).join("")}</ul>`;
  }

  // Follow-up #1: wait up to `seconds` for a tunnel to reach "up".
  async function waitForUp(id, seconds) {
    const end = Date.now() + seconds * 1000;
    while (Date.now() < end) {
      try {
        const st = await api("GET", "/api/state");
        ingestState(st);
        const x = (st.tunnels || []).find((v) => v.id === id);
        if (x && x.status && x.status.state === "up") return true;
      } catch { /* keep waiting */ }
      await new Promise((r) => setTimeout(r, 3000));
    }
    return false;
  }
  function offerRollback(title, msg, onRollback) {
    const close = modal(`<h2>${esc(title)}</h2><p>${esc(msg)}</p>
      <div class="row-actions">
        <button class="btn primary" id="rb-yes">${esc(t("rollback"))}</button>
        <button class="btn" id="rb-no">${esc(t("rollback_keep"))}</button>
      </div>`);
    const yes = document.getElementById("rb-yes");
    if (yes) yes.addEventListener("click", async () => { close(); try { await onRollback(); } catch (e) { toast(e.message, "error"); } });
    const no = document.getElementById("rb-no");
    if (no) no.addEventListener("click", () => close());
  }

  function kindFa(k) {
    return { server: t("kind_server"), tunnel: t("kind_tunnel"), panel: t("kind_panel"), auth: t("kind_auth") }[k] || k;
  }
  function levelFa(l) {
    return { info: t("level_info"), warn: t("level_warn"), error: t("level_error") }[l] || l;
  }
  function smartReasonFa(r) {
    if (!r) return "";
    const low = String(r).toLowerCase();
    if (/faster|lower (rtt|latency)|best/.test(low)) return "مسیر سریع‌تر پیدا شد";
    if (/down|fail|loss|unreachable/.test(low)) return "مسیر قبلی از کار افتاد";
    if (/recover/.test(low)) return "مسیر قبلی برگشت";
    return "مسیر عوض شد";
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
      $app.innerHTML = `<div class="boot"><p>${esc(e.message)}</p><button class="btn primary" id="boot-retry">${esc(t("boot_retry"))}</button></div>`;
      const b = document.getElementById("boot-retry");
      if (b) b.addEventListener("click", () => boot());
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
          ${langSwitchHTML()}
        </form>
      </div>`;
    wireLangSwitch($app);
    document.getElementById("setup-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const pw = document.getElementById("pw").value;
      const pw2 = document.getElementById("pw2").value;
      const err = document.getElementById("setup-err");
      err.hidden = true;
      if (pw !== pw2) { err.textContent = t("password_mismatch"); err.hidden = false; return; }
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
          ${langSwitchHTML()}
        </form>
      </div>`;
    wireLangSwitch($app);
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
      <button type="button" class="btn small preset-btn" data-preset="backpack">${esc(t("preset_backpack"))}</button>
      <label class="trow"><span>${esc(t("low_power"))}<small>${esc(t("low_power_hint"))}</small></span><input type="checkbox" id="lowpower-toggle"${S.lowPower ? " checked" : ""}></label>`;
  }

  async function renderApp() {
    $app.innerHTML = `
      <div class="app-shell">
        <div class="main-col">
          <header class="topbar">
            <div class="brand"><span class="logo">${GHOST_SVG}</span><span>Ghost7X<br><small><span id="ver"></span> · <span id="srv-meta"></span></small></span></div>
            <span class="top-summary" id="top-summary"></span>
            <div class="top-actions">
              <button class="icon-btn" id="refresh-btn" type="button" aria-label="${esc(t("refresh"))}" ${S.lowPower ? "" : "hidden"}>${icon("refresh")}</button>
              <button class="icon-btn" id="palette-btn" type="button" aria-label="${esc(t("palette_hint"))}">${icon("search")}</button>
              <button class="icon-btn lang-btn" id="lang-btn" type="button" aria-label="${esc(t("language"))}">${S.lang === "fa" ? "EN" : "فا"}</button>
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
      S.openTunnel = null;
      S.formDirty = false;
      paint();
      syncHash();
    });
    document.getElementById("logout-top").addEventListener("click", () => doLogout());
    const langBtn = document.getElementById("lang-btn");
    if (langBtn) langBtn.addEventListener("click", () => setLang(S.lang === "fa" ? "en" : "fa"));
    const paletteBtn = document.getElementById("palette-btn");
    if (paletteBtn) paletteBtn.addEventListener("click", () => {
      const w = document.getElementById("palette");
      if (!w) return;
      w.hidden = false;
      const inp = w.querySelector("#palette-input");
      if (inp) inp.focus();
    });
    const refreshBtn = document.getElementById("refresh-btn");
    if (refreshBtn) refreshBtn.addEventListener("click", () => refresh());
    if (!S._hashWired && typeof window !== "undefined" && window.addEventListener) {
      S._hashWired = true;
      window.addEventListener("hashchange", () => {
        if (applyHash()) { S.formDirty = false; paint(); }
      });
    }
    if (!S._dirtyWired) {
      S._dirtyWired = true;
      const markDirty = (ev) => {
        const el = ev.target;
        if (el && el.closest && el.closest("#main") && /^(INPUT|SELECT|TEXTAREA)$/.test(el.tagName)) S.formDirty = true;
      };
      $app.addEventListener("input", markDirty);
      $app.addEventListener("change", markDirty);
    }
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
      const go = (el) => { S.view = el.dataset.goto; S.formDirty = false; paint(); syncHash(); };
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
    applyHash();
    await refresh();
    startStream();
    installPalette();
    positionTour();
  }

  function startStream() {
    if (S.es || !window.EventSource || S.lowPower) return;
    const es = new EventSource("/api/stream");
    S.es = es;
    es.addEventListener("state", (ev) => {
      try { ingestState(JSON.parse(ev.data)); paint(); } catch { /* ignore */ }
    });
    es.addEventListener("error", () => {
      if (es.readyState === EventSource.CLOSED) {
        S.es = null;
        if (S.lowPower) return;
        // A closed stream may mean the session ended: probe once and say so
        // instead of retrying forever.
        api("GET", "/api/session").then((sess) => {
          if (sess && sess.authenticated) setTimeout(startStream, 3000);
          else showSessionExpired();
        }).catch((e) => {
          if (e && e.status === 401) showSessionExpired();
          else setTimeout(startStream, 3000);
        });
      }
    });
  }

  function showSessionExpired() {
    if (S._sessExpired) return;
    S._sessExpired = true;
    if (S.es) { try { S.es.close(); } catch { /* ignore */ } S.es = null; }
    modal(`<h2>Ghost7X</h2><p>${esc(t("session_expired"))}</p>
      <div class="row-actions"><button class="btn primary" id="sess-login">${esc(t("login"))}</button></div>`);
    const b = document.getElementById("sess-login");
    if (b) b.addEventListener("click", () => { S._sessExpired = false; renderLogin(); });
  }

  async function refresh() {
    try {
      ingestState(await api("GET", "/api/state"));
      S.formDirty = false;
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
    const anyOnline = servers.some((sv) => sv.online);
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
    // UsagePoint.At is unix SECONDS: dt is the plain difference in seconds
    // (the old code fed it to `new Date()` as ms, inflating rates x1000).
    const bucketDt = (() => {
      if (series.length < 2) return 60;
      const dt = (Number(series[series.length - 1].at) || 0) - (Number(series[series.length - 2].at) || 0);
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
      <div class="strip-head"><h2>${esc(t("server_strip"))}</h2><span class="hint" dir="ltr">${esc(host.name)} · ${esc(host.address)} · ${esc(host.version || "")}</span>${anyOnline ? "" : `<span class="err">${esc(t("no_server_online"))}</span>`}</div>
      <div class="srv-grid">
        <div class="card srv-stat">
          <div class="hs-top"><span class="hs-num num">${cpu}<small>%</small></span><span class="hs-label">${esc(t("cpu"))}</span></div>
          <div class="dashline"></div>
          <div class="hs-sub">${host.load1 != null ? `${esc(t("cpu_load"))} ${Number(host.load1).toFixed(2)} (${esc(t("cpu_load_hint"))})` : `${esc(t("up_for"))} ${uptimeStr(host.uptime_sec || 0)}`}</div>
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
    const panelVer = st.info && st.info.version;
    (st.tunnels || []).forEach((x) => {
      if ((x.problems || []).length) n += x.problems.length;
      else if (x.status && x.status.state === "down") n += 1;
      else {
        const s = x.status || {};
        if (s.state === "degraded") n += 1;
        if (s.streams_max > 0 && (s.streams || 0) / s.streams_max >= 0.8) n += 1;
      }
    });
    (st.servers || []).forEach((sv) => {
      if (!sv.online) n += 1;
      else {
        if (sv.cpu_pct != null && sv.cpu_pct >= 80) n += 1;
        if (sv.version && panelVer && sv.version !== panelVer) n += 1;
      }
    });
    return n;
  }

  function paintHealth() {
    const st = S.state;
    if (!st) return;
    const servers = st.servers || [];
    const online = servers.filter((sv) => sv.online).length;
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
    const sum = document.getElementById("top-summary");
    if (sum) {
      const up = (st.tunnels || []).filter((x) => x.status && x.status.state === "up").length;
      sum.textContent = `${online} ${t("servers_online")} · ${up} ${t("tunnels_up")}`;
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
    // A1: never rebuild the view while a modal is open, while any form in
    // the view is dirty (unsaved input), while a test is running, or while
    // focus is inside a form field — an SSE push would destroy the draft
    // and eat keystrokes / results. The strip above still updates.
    const modalRoot = document.getElementById("modal-root");
    if (modalRoot && modalRoot.innerHTML.trim()) return;
    if (S.formDirty || S.testing) return;
    const ae = document.activeElement;
    if (ae && main.contains(ae) && /^(INPUT|SELECT|TEXTAREA)$/.test(ae.tagName)) return;
    if (S.view === "overview") viewOverview(main);
    else if (S.view === "tunnels") viewTunnels(main);
    else if (S.view === "test") viewSpeedtest(main);
    else if (S.view === "terminal") viewLogs(main);
    else viewManage(main);
    // Deep link #/tunnels/<id>: open that tunnel's edit dialog once.
    if (S.view === "tunnels" && S.openTunnel) {
      const oid = S.openTunnel;
      S.openTunnel = null;
      openTunnelEdit(oid);
    }
    syncHash();
  }

  function serverName(id) {
    const s = (S.state.servers || []).find((x) => x.id === id);
    return s ? s.name : id;
  }

  function tunnelName(id) {
    const x = (S.state.tunnels || []).find((v) => v.id === id);
    return x ? x.name : id;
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
    const panelVer = st.info && st.info.version;
    tunnels.forEach((x) => {
      (x.problems || []).forEach((p) => probLines.push(`${x.name}: ${p}`));
      if (!(x.problems || []).length && x.status && x.status.state === "down") probLines.push(`${x.name}: ${t("st_down")}`);
      const xs = x.status || {};
      if (xs.state === "degraded") probLines.push(`${x.name}: ${t("st_degraded")}`);
      if (xs.streams_max > 0 && (xs.streams || 0) / xs.streams_max >= 0.8) probLines.push(`${x.name}: ${t("streams_label")} ${xs.streams}/${xs.streams_max} — ${xs.full ? t("streams_full") : t("streams_attention")}`);
    });
    servers.forEach((sv) => {
      if (!sv.online) probLines.push(`${sv.name}: ${t("st_down")}`);
      if (sv.online && sv.cpu_pct != null && sv.cpu_pct >= 80) probLines.push(`${sv.name}: ${t("cpu_busy")} (${Math.round(sv.cpu_pct)}٪)`);
      if (sv.online && sv.version && panelVer && sv.version !== panelVer) probLines.push(`${sv.name}: ${t("version_old")} (${sv.version}؛ ${t("panel")} ${panelVer})`);
    });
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
        <p class="hint mt">${esc(t("diagnose_lead"))}</p>
        <div id="ov-diag" class="mt">${diagBoxHTML()}</div>
        <h3 class="mt">${esc(t("health_title"))}</h3>
        <div id="ov-health" class="mt">${S.healthCache ? renderHealth(S.healthCache) : `<p class="hint">…</p>`}</div>
        <div class="row-actions"><button class="btn small" id="ov-health-refresh">${esc(t("health_refresh"))}</button></div>
      </section>`;
    const dg = document.getElementById("ov-diagnose");
    if (dg) dg.addEventListener("click", async () => {
      if (S.diagRunning) return;
      S.diagRunning = true;
      dg.disabled = true;
      const box = document.getElementById("ov-diag");
      if (box) box.innerHTML = `<p class="hint">${esc(t("diag_running"))}</p>`;
      try {
        const r = await api("POST", "/api/health/diagnose", {});
        const cmds = (r && r.commands) || [];
        const srvList = S.state.servers || [];
        const results = [];
        for (let i = 0; i < cmds.length; i++) {
          const c = await pollCommand(cmds[i], 60000);
          // The command result carries its server_id: use it, not the
          // index — an offline server gets no command, which would shift
          // an index-based mapping onto the wrong server.
          const srv = (c.server_id && srvList.find((s) => s.id === c.server_id)) || srvList[i];
          results.push({ server: srv ? srv.name : `server ${i + 1}`, text: c.result || "", diagnosis: c.diagnosis || null });
        }
        S.diagResults = results;
        S.diagOffline = (r && r.offline) || [];
        toast(t("diagnose_started"), "ok");
      } catch (e) {
        toast(e.message, "error");
        if (box) box.innerHTML = `<p class="err">${esc(e.message)}</p>`;
      }
      S.diagRunning = false;
      dg.disabled = false;
      paint();
    });
    const hr = document.getElementById("ov-health-refresh");
    if (hr) hr.addEventListener("click", async () => {
      const h = await loadHealth(true);
      const box = document.getElementById("ov-health");
      if (box && S.view === "overview") box.innerHTML = renderHealth(h);
    });
    loadHealth(false).then((h) => {
      const box = document.getElementById("ov-health");
      if (box && S.view === "overview") box.innerHTML = renderHealth(h);
    });
  }

  // Diagnose results live in S.diagResults so they survive SSE repaints.
  // Offline servers (S.diagOffline) never got a command: say so in plain
  // Persian instead of leaving them out silently.
  function diagBoxHTML() {
    if (S.diagRunning) return `<p class="hint">${esc(t("diag_running"))}</p>`;
    if (!S.diagResults) return "";
    const off = (S.diagOffline || []).map((n) => `<p class="hint">${esc(t("diag_offline").replace("{name}", n))}</p>`).join("");
    const out = renderDiagnose(S.diagResults);
    return `<h3>${esc(t("diag_title"))}</h3>` + off + (out.bad ? out.html : `<p class="hint">${esc(t("diag_no_problems"))}</p>${out.html}`);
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
    // D1: live throughput (bytes/s from the status), Smart Path and streams.
    const liveLine = (s.tx_rate != null || s.rx_rate != null)
      ? `<span class="bp-sub" dir="ltr">↓ ${s.rx_rate != null ? esc(rateStr(s.rx_rate)) : "—"} · ↑ ${s.tx_rate != null ? esc(rateStr(s.tx_rate)) : "—"}</span>` : "";
    let smartLine = "";
    const sm = s.smart;
    if (sm && sm.enabled) {
      const cands = sm.candidates || [];
      const allBad = cands.length > 0 && !cands.some((c) => c.up);
      const activeName = sm.active ? tunnelName(sm.active) : "";
      const candTxt = cands.map((c) => `${tunnelName(c.tunnel_id)} ${Math.round(c.score)}${c.up ? "" : " ✗"}`).join(" · ");
      smartLine = `<div class="hint">${esc(t("smart_title"))}: ${activeName ? `${esc(t("smart_active"))} ${esc(activeName)}` : "—"}${sm.switch_reason ? ` — ${esc(t("smart_reason"))}: ${esc(smartReasonFa(sm.switch_reason))}` : ""}${candTxt ? `<br>${esc(t("smart_candidates"))}: ${esc(candTxt)}` : ""}${allBad ? `<br><span class="err">${esc(t("smart_all_bad"))}</span>` : ""}</div>`;
    }
    let streamsLine = "";
    if (s.streams_max > 0) {
      const pct = (s.streams || 0) / s.streams_max;
      const warn = s.full || pct >= 0.8;
      streamsLine = `<div class="hint">${esc(t("streams_label"))}: <span dir="ltr">${s.streams || 0}/${s.streams_max}</span>${warn ? ` — <span class="err">${esc(s.full ? t("streams_full") : t("streams_attention"))}</span>` : ""}</div>`;
    } else if ((s.streams || 0) > 0) {
      streamsLine = `<div class="hint">${esc(t("streams_label"))}: <span dir="ltr">${s.streams}</span></div>`;
    }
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
          ${s.loss_pct != null ? `<span class="loss num">${esc(t("loss"))} ${Number(s.loss_pct).toFixed(1)}%</span>` : ""}
          <span class="live-dot ${state === "up" ? "up" : "down"}"></span><span>${esc(state === "up" ? t("online") : (t("st_" + state) || state))}</span>
        </div>
      </div>
      <div class="bp-badges">${badges}${ports ? `<span class="bp-ports" dir="ltr">${esc(ports)}</span>` : ""}<select class="live-select ${x.enabled ? "live" : "paused"}" data-live="${esc(x.id)}" aria-label="${esc(t("live"))}"><option value="live"${x.enabled ? " selected" : ""}>${esc(t("live"))}</option><option value="paused"${x.enabled ? "" : " selected"}>${esc(t("paused"))}</option></select></div>
      <div class="bp-lat dots">
        <div class="bp-lat-num">
          <span class="num" dir="ltr">${s.rtt_ms ? Number(s.rtt_ms).toFixed(1) : "—"}<small>${s.rtt_ms ? " ms" : " " + esc(t("no_ping"))}</small></span>
          <span class="bp-sub" dir="ltr">${bytes(totalBytes)}${upMin ? " · " + esc(t("up_for")) + " " + upMin + " " + esc(t("minute")) : ""}</span>
          <span class="bp-sub" dir="ltr">${esc(addr)}${addr && x.carrier_port ? " · " : ""}${x.carrier_port ? esc(t("carrier_port")) + " " + x.carrier_port : ""}</span>
          ${liveLine}
        </div>
        ${rttSparkline(x.id, s.rtt_ms, state)}
      </div>
      ${smartLine}${streamsLine}
      ${probs}${down}
      <div class="quota-row">
        <span class="num" dir="ltr">${esc(quotaLabel)}</span>
        ${segBar(pct, 24, pct >= 100 ? "over" : pct >= 80 ? "hot" : "")}
        ${qbytes > 0 && pct >= 80 ? `<span class="err">${esc(pct >= 100 ? t("quota_warn_full") : t("quota_warn_80"))}</span>` : ""}
        <button class="icon-btn" data-act="edit" data-id="${esc(x.id)}" title="${esc(t("edit_tunnel"))}" aria-label="${esc(t("edit_tunnel"))}">${icon("edit")}</button>
      </div>
      <div class="ic-foot">
        <span class="num" dir="ltr">↓ ${bytes(x.month_rx)} · ↑ ${bytes(x.month_tx)}</span>
        <span class="foot-btns">
          <button class="icon-btn" data-act="edit" data-id="${esc(x.id)}" title="${esc(t("edit_tunnel"))}" aria-label="${esc(t("edit_tunnel"))}">${icon("edit")}</button>
          <button class="icon-btn" data-act="copyaddr" data-id="${esc(x.id)}" data-addr="${esc(entryAddr)}" title="${esc(t("copy"))}" aria-label="${esc(t("copy"))}">${icon("copy")}</button>
          <button class="icon-btn" data-act="speed" data-id="${esc(x.id)}" title="${esc(t("speedtest"))}" aria-label="${esc(t("speedtest"))}">${icon("speedtest")}</button>
          <button class="icon-btn menu-btn" data-act="menu" data-id="${esc(x.id)}" title="${esc(t("options"))}" aria-label="${esc(t("options"))}">${esc(t("options"))}</button>
        </span>
      </div>
    </article>`;
  }

  function tunnelCards(tunnels) {
    if (!tunnels.length) return `<p class="hint">${esc(t("no_tunnels"))}</p>`;
    return `<div class="cards">${tunnels.map((x) => tunnelCard(x)).join("")}</div>`;
  }

  // "More" menu of a tunnel card: the actions that do not fit as icons,
  // as plain text buttons (toggle / restart / logs / move up-down / delete).
  // Move up is disabled on the first tunnel, move down on the last.
  function showTunnelMenu(id) {
    const list = S.state.tunnels || [];
    const idx = list.findIndex((v) => v.id === id);
    const x = list[idx];
    if (!x) return;
    const close = modal(`<h2>${esc(x.name)}</h2>
      <div class="row-actions">
        <button class="btn" data-act="toggle" data-id="${esc(id)}">${esc(t("toggle"))}</button>
        <button class="btn" data-act="restart" data-id="${esc(id)}">${esc(t("restart"))}</button>
        <button class="btn" data-act="logs" data-id="${esc(id)}">${esc(t("logs"))}</button>
        <button class="btn" data-act="move-up" data-id="${esc(id)}"${idx <= 0 ? " disabled" : ""}>${esc(t("move_up"))}</button>
        <button class="btn" data-act="move-down" data-id="${esc(id)}"${idx >= list.length - 1 ? " disabled" : ""}>${esc(t("move_down"))}</button>
        <button class="btn danger" data-act="delete" data-id="${esc(id)}">${esc(t("remove"))}</button>
      </div>`);
    const root = document.getElementById("modal-root");
    wireTunnelActions(root);
    root.querySelectorAll("[data-act]").forEach((b) => b.addEventListener("click", () => close()));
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
            S.autorun = true;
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
          else if (act === "move-up" || act === "move-down") {
            // Arrange: post the FULL order (every tunnel id exactly once,
            // the moved one swapped with its neighbour).
            const ids = (S.state.tunnels || []).map((v) => v.id);
            const i = ids.indexOf(id);
            const j = i + (act === "move-up" ? -1 : 1);
            if (i < 0 || j < 0 || j >= ids.length) return;
            const tmp = ids[i]; ids[i] = ids[j]; ids[j] = tmp;
            await api("POST", "/api/tunnels/order", { ids });
          }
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
  // "tcp"). "More options" also holds the entry/exit server dropdowns:
  // changing them moves the tunnel (the backend restarts it on the new
  // sides); leaving them alone changes nothing about the servers.
  function openTunnelEdit(id) {
    const cur = (S.state.tunnels || []).find((x) => x.id === id);
    if (!cur) return;
    const o = cur.options || {};
    // Server dropdowns for a move: current values preselected. If the
    // current server is gone from the list, keep it as a fallback option
    // so saving does not silently move the tunnel somewhere else.
    const serverOptions = (currentId) => {
      const list = (S.state.servers || []);
      let html = list.map((s) => `<option value="${esc(s.id)}"${s.id === currentId ? " selected" : ""}>${esc(s.name)}</option>`).join("");
      if (currentId && !list.some((s) => s.id === currentId)) html += `<option value="${esc(currentId)}" selected>${esc(serverName(currentId))}</option>`;
      return html;
    };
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
            <label class="field"><span>${esc(t("smart_group") || "Smart group")}<small>${esc(t("smart_group_hint"))}</small></span><input id="te-group" dir="ltr" value="${esc(cur.smart_group || "")}"></label>
          </div>
          <div class="row">
            <label class="field"><span>${esc(t("entry"))}</span><select id="te-entry">${serverOptions(cur.entry)}</select></label>
            <label class="field"><span>${esc(t("exit"))}</span><select id="te-exit">${serverOptions(cur.exit)}</select></label>
            <div class="field"><span>&nbsp;</span><button type="button" class="btn small" id="te-swap">${esc(t("swap_entry_exit"))}</button></div>
          </div>
          <p class="hint">${esc(t("move_note"))}</p>
          <p class="hint" id="te-transport-hint" hidden></p>
          <div class="row">
            <label class="field"><span>${esc(t("duplicate"))} (0–3)<small>${esc(t("duplicate_hint"))}</small></span><input id="te-dup" type="number" min="0" max="3" dir="ltr" value="${num(o.duplicate)}"></label>
            <label class="field"><span>${esc(t("restart_every"))}<small>${esc(t("restart_every_hint"))}</small></span><input id="te-restart" type="number" min="0" dir="ltr" value="${num(o.restart_every_minutes)}"></label>
            <label class="field"><span>${esc(t("mimicry"))}<small>${esc(t("mimicry_hint"))}</small></span><select id="te-mimicry">${["none", "chrome", "instagram", "whatsapp"].map((x) => `<option value="${x}"${(o.mimicry || "none") === x ? " selected" : ""}>${x}</option>`).join("")}</select></label>
            <label class="field"><span>${esc(t("rotate_seconds"))}<small>${esc(t("rotate_seconds_hint"))}</small></span><input id="te-rotate" type="number" min="0" dir="ltr" value="${num(o.rotate_seconds)}"></label>
            <label class="field"><span>${esc(t("time_key_seconds"))}<small>${esc(t("time_key_seconds_hint"))}</small></span><input id="te-timekey" type="number" min="0" dir="ltr" value="${num(o.time_key_seconds)}"></label>
            <label class="field"><span>${esc(t("tls_mode"))}<small>${esc(t("tls_mode_hint"))}</small></span><select id="te-tls">${[["self-signed", t("tls_self")], ["letsencrypt", t("tls_le")], ["own", t("tls_own")]].map(([v, label]) => `<option value="${v}"${(o.tls_mode || "self-signed") === v ? " selected" : ""}>${esc(label)}</option>`).join("")}</select></label>
            <label class="field"><span>${esc(t("ws_path"))}</span><input id="te-wspath" dir="ltr" value="${esc(o.ws_path || "")}"></label>
            <label class="field"><span>${esc(t("ws_host"))}</span><input id="te-wshost" dir="ltr" value="${esc(o.ws_host || "")}"></label>
            <label class="field"><span>${esc(t("fallbacks") || "Fallbacks")}</span><input id="te-fallbacks" dir="ltr" placeholder="wss-mux, quic" value="${esc((cur.fallbacks || []).join(", "))}"></label>
          </div>
          <label class="trow"><span>${esc(t("smart_path"))}<small>${esc(t("smart_path_hint"))}</small></span><input type="checkbox" id="te-smart"${o.smart_path ? " checked" : ""}></label>
          <label class="trow"><span>${esc(t("sealed_quic"))}<small>${esc(t("sealed_quic_hint"))}</small></span><input type="checkbox" id="te-sealed"${o.sealed_quic ? " checked" : ""}></label>
          <label class="trow"><span>${esc(t("health_probe"))}<small>${esc(t("health_probe_hint"))}</small></span><input type="checkbox" id="te-probe"${o.health_probe ? " checked" : ""}></label>
          <label class="trow"><span>${esc(t("speedtest"))}<small>${esc(t("speedtest_hint"))}</small></span><input type="checkbox" id="te-speed"${o.speedtest ? " checked" : ""}></label>
        </details>
        <p class="err" id="te-err" hidden></p>
        <pre id="te-pre" hidden></pre>
        <div id="te-logs" class="mt" hidden></div>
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
    document.getElementById("te-history").addEventListener("click", () => showLogs(id, document.getElementById("te-logs")));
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
    // Swap swaps the two server dropdowns. Both lists hold the same
    // servers, but a fallback option may exist in only one of them — make
    // sure the swapped value has an option before assigning it.
    document.getElementById("te-swap").addEventListener("click", () => {
      const e = document.getElementById("te-entry");
      const x = document.getElementById("te-exit");
      const ensureOpt = (sel, val) => {
        if (val && !Array.from(sel.options || []).some((o) => o.value === val)) {
          const opt = document.createElement("option");
          opt.value = val; opt.textContent = serverName(val); sel.appendChild(opt);
        }
      };
      ensureOpt(e, x.value); ensureOpt(x, e.value);
      const tmp = e.value; e.value = x.value; x.value = tmp;
      dirty();
    });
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
      // Entry/exit come from the dropdowns. The backend needs them present
      // in a full PUT (absent decodes as "" and is rejected as a move to a
      // missing server), so they are always sent: unchanged values equal
      // the stored ones and the backend does not restart for a move.
      const entryNow = document.getElementById("te-entry").value;
      const exitNow = document.getElementById("te-exit").value;
      return tunnelPutBody(cur, {
        name: document.getElementById("te-name").value.trim(),
        entry: entryNow,
        exit: exitNow,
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
        out.textContent = renderPreflight(r && r.checks) || t("no_data");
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
      // A tunnel needs two different servers: block the save here in
      // plain Persian instead of letting the backend 400 it.
      if (document.getElementById("te-entry").value === document.getElementById("te-exit").value) {
        err.textContent = t("entry_exit_same");
        err.hidden = false;
        return;
      }
      const prevBody = tunnelPutBody(cur, {});
      try {
        await api("PUT", `/api/tunnels/${encodeURIComponent(id)}`, readDraft());
        toast(t("edit_saved"), "ok");
        close();
        // Wait up to 30 s for the tunnel to come back; offer a one-click
        // rollback to the previous config if it does not.
        const up = await waitForUp(id, 30);
        if (up) { toast(t("wait_up"), "ok"); }
        else {
          offerRollback(t("wait_failed"), t("rollback_edit_msg"), async () => {
            await api("PUT", `/api/tunnels/${encodeURIComponent(id)}`, prevBody);
            toast(t("rollback_done"), "ok");
            await refresh();
          });
        }
        await refresh();
      } catch (e) {
        const probs = (e.data && e.data.problems) || [];
        err.textContent = probs.length ? probs.join(" · ") : e.message;
        err.hidden = false;
      }
    });
  }

  async function showLogs(id, inlineEl) {
    let lines = [];
    try { lines = await api("GET", `/api/tunnels/${encodeURIComponent(id)}/logs`); } catch (e) { toast(e.message, "error"); return; }
    const text = (lines || []).map((l) => `[${when(l.at)}] ${levelFa(l.level || "info")} ${l.msg || l.message || ""}`).join("\n") || t("no_events");
    if (inlineEl) {
      // A4: render INSIDE the edit dialog — the old modal() call replaced
      // #modal-root and destroyed the edit form and its draft.
      inlineEl.innerHTML = `<pre>${esc(text)}</pre>`;
      inlineEl.hidden = false;
      return;
    }
    modal(`<h2>${esc(t("logs"))}</h2><pre>${esc(text)}</pre>`);
  }

  function modal(html, wide) {
    const root = document.getElementById("modal-root");
    root.innerHTML = `<div class="modal-backdrop"><div class="card modal${wide ? " wide" : ""}">${html}
      <div class="modal-foot"><button class="btn" id="modal-close">${esc(t("close"))}</button></div></div></div>`;
    const close = () => { root.innerHTML = ""; S.formDirty = false; };
    document.getElementById("modal-close").addEventListener("click", close);
    root.querySelector(".modal-backdrop").addEventListener("click", (ev) => {
      if (ev.target === ev.currentTarget) close();
    });
    return close;
  }

  // ---- usage ------------------------------------------------------------

  // Usage (D3): period selector today/7d/30d/total over /api/usage?days=,
  // totals computed client-side, per-exit-server bars from this month's
  // tunnel counters in state. Reset uses DELETE /api/usage (usage rows
  // only — tunnels and servers are untouched).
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
            <select id="u-period">
              <option value="1">${esc(t("period_today"))}</option>
              <option value="7" selected>${esc(t("period_7d"))}</option>
              <option value="30">${esc(t("period_30d"))}</option>
              <option value="3650">${esc(t("period_total"))}</option>
            </select></label>
          <div class="field"><span>&nbsp;</span><button class="btn" id="u-refresh">${esc(t("refresh"))}</button></div>
          <div class="field"><span>&nbsp;</span><button class="btn danger" id="u-reset">${esc(t("usage_reset"))}</button></div>
        </div>
        <div id="u-body" class="mt"><p class="hint">${esc(t("loading"))}</p></div>
      </section>`;

    const body = main.querySelector("#u-body");
    const perServerBars = () => {
      if (main.querySelector("#u-tunnel").value) return "";
      const byExit = {};
      (S.state.tunnels || []).forEach((x) => {
        const tot = (Number(x.month_tx) || 0) + (Number(x.month_rx) || 0);
        if (!tot) return;
        byExit[x.exit] = (byExit[x.exit] || 0) + tot;
      });
      const entries = Object.entries(byExit).sort((a, b) => b[1] - a[1]);
      if (!entries.length) return "";
      const max = entries[0][1];
      return `<h3 class="mt">${esc(t("usage_per_server"))}</h3>
        ${entries.map(([sid, tot]) => `<div class="meter-row"><span>${esc(serverName(sid))}</span><div class="meter"><i style="width:${Math.max(2, Math.round((tot / max) * 100))}%"></i></div><span class="mv num" dir="ltr">${esc(bytes(tot))}</span></div>`).join("")}`;
    };
    const load = async () => {
      const id = main.querySelector("#u-tunnel").value;
      const days = Number(main.querySelector("#u-period").value) || 7;
      const q = new URLSearchParams({ days: String(days), hours: String(Math.min(days, 30) * 24) });
      if (id) q.set("tunnel", id);
      let data;
      try { data = await api("GET", `/api/usage?${q}`); } catch (e) { body.innerHTML = `<p class="err">${esc(e.message)}</p>`; return; }
      const series = data.series || [];
      const daily = data.daily || [];
      const totTx = daily.reduce((a, p) => a + (Number(p.tx) || 0), 0);
      const totRx = daily.reduce((a, p) => a + (Number(p.rx) || 0), 0);
      const rows = daily.map((p) => `<tr>
          <td dir="ltr">${esc(day(p.at))}</td>
          <td dir="ltr">${bytes(p.rx)}</td>
          <td dir="ltr">${bytes(p.tx)}</td>
          <td dir="ltr">${bytes((Number(p.tx) || 0) + (Number(p.rx) || 0))}</td>
        </tr>`).join("");
      body.innerHTML = `
        <h3>${esc(t("traffic_24h"))}</h3>
        ${sparkline(series)}
        <h3 class="mt">${esc(t("total"))}</h3>
        <p class="num" dir="ltr">↓ ${bytes(totRx)} · ↑ ${bytes(totTx)} · ${bytes(totRx + totTx)}</p>
        ${perServerBars()}
        <h3 class="mt">${esc(t("daily"))}</h3>
        ${rows ? `<div style="overflow:auto"><table>
          <thead><tr><th>${esc(t("date"))}</th><th>${esc(t("download"))}</th><th>${esc(t("upload"))}</th><th>${esc(t("total"))}</th></tr></thead>
          <tbody>${rows}</tbody>
          <tfoot><tr><td>${esc(t("total"))}</td><td dir="ltr">${bytes(totRx)}</td><td dir="ltr">${bytes(totTx)}</td><td dir="ltr">${bytes(totRx + totTx)}</td></tr></tfoot></table></div>` : `<p class="hint">${esc(t("no_data"))}</p>`}`;
    };
    main.querySelector("#u-tunnel").addEventListener("change", load);
    main.querySelector("#u-period").addEventListener("change", load);
    main.querySelector("#u-refresh").addEventListener("click", load);
    // Reset usage: DELETE /api/usage, with ?tunnel= when a tunnel filter
    // is selected, else all tunnels. Wired by id (not main.querySelector)
    // so the DOM harness can capture the button's handler.
    document.getElementById("u-reset").addEventListener("click", async () => {
      const id = main.querySelector("#u-tunnel").value;
      if (!confirm(t("usage_reset_confirm"))) return;
      try {
        await api("DELETE", `/api/usage${id ? `?tunnel=${encodeURIComponent(id)}` : ""}`);
        toast(t("usage_reset_done"), "ok");
        await load();
      } catch (e) { toast(e.message, "error"); }
    });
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
            <select id="l-kind">${kinds.map((k) => `<option value="${k}">${esc(k ? kindFa(k) : t("all"))}</option>`).join("")}</select></label>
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
          <span class="lvl ${esc(x.level || "info")}">${esc(levelFa(x.level || "info"))}</span>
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
          <button type="button" class="addr-copy hint" data-addr="${esc(s.address)}:${esc(s.agent_port || "")}" title="${esc(t("copy"))}" dir="ltr">${esc(s.address)}:${esc(s.agent_port || "")}</button>
        </div>
        ${s.online ? `<span class="badge up">${esc(t("online"))}</span>` : `<span class="badge down">${esc(t("offline"))}</span>`}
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
          <div class="hs-sub">${s.load1 != null ? `${esc(t("cpu_load"))} ${Number(s.load1).toFixed(2)} (${esc(t("cpu_load_hint"))})` : s.uptime_sec ? `${esc(t("up_for"))} ${uptimeStr(s.uptime_sec)}` : esc(s.version || "—")}</div>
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

  // Servers as compact rows (#5): same actions as the cards.
  function serverRows(servers) {
    return `<div style="overflow:auto"><table>
      <thead><tr><th>${esc(t("name"))}</th><th>${esc(t("address"))}</th><th>${esc(t("role"))}</th><th>${esc(t("status"))}</th><th>${esc(t("cpu"))}</th><th>${esc(t("ram"))}</th><th>${esc(t("actions"))}</th></tr></thead>
      <tbody>${servers.map((sv) => `<tr>
        <td>${esc(sv.name)}</td>
        <td><button type="button" class="addr-copy" data-addr="${esc(sv.address)}:${esc(sv.agent_port || "")}" dir="ltr">${esc(sv.address)}:${esc(sv.agent_port || "")}</button></td>
        <td>${esc(t("role_" + (sv.role || "both")) || sv.role)}</td>
        <td>${sv.online ? `<span class="badge up">${esc(t("online"))}</span>` : `<span class="badge down">${esc(t("offline"))}</span>`}</td>
        <td dir="ltr">${Math.round(sv.cpu_pct || 0)}%</td>
        <td dir="ltr">${Math.round(sv.ram_pct || 0)}%</td>
        <td><div class="row-actions">
          <button class="btn small" data-sact="reverse" data-id="${esc(sv.id)}">${esc(t("reverse_agent"))}</button>
          <button class="btn small" data-sact="reconnect" data-id="${esc(sv.id)}">${esc(t("reconnect"))}</button>
          <button class="btn small" data-sact="enroll" data-id="${esc(sv.id)}">${esc(t("install_cmd"))}</button>
          <button class="btn small" data-sact="rotate" data-id="${esc(sv.id)}">${esc(t("rotate"))}</button>
          <button class="btn small danger" data-sact="delete" data-id="${esc(sv.id)}">${esc(t("remove"))}</button>
        </div></td></tr>`).join("")}</tbody></table></div>`;
  }

  function viewServers(main) {
    const servers = S.state.servers || [];
    main.innerHTML = `
      <section class="card">
        <div class="view-head"><h2>${esc(t("nav_servers"))}</h2>
          <span class="head-btns"><span class="seg">
            <button type="button" data-sview="cards" class="${S.serversView === "cards" ? "active" : ""}">${esc(t("view_cards"))}</button>
            <button type="button" data-sview="rows" class="${S.serversView === "rows" ? "active" : ""}">${esc(t("view_rows"))}</button>
          </span></span></div>
        ${servers.length ? (S.serversView === "rows" ? serverRows(servers) : `<div class="cards">${servers.map(serverCard).join("")}</div>`) : `<p class="hint">${esc(t("empty_servers"))}</p>`}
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

    main.querySelectorAll("[data-sview]").forEach((b) => b.addEventListener("click", () => {
      S.serversView = b.dataset.sview;
      localStorage.setItem("g7x.serversView", S.serversView);
      viewServers(main);
    }));
    main.querySelectorAll("[data-addr]").forEach((b) => b.addEventListener("click", () => copyText(b.dataset.addr || "", b)));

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
                <label class="field"><span>${esc(t("link_transport"))}</span><select id="rc-link">${[["auto", t("link_auto")], ["tcp", t("link_tcp")], ["kcp", t("link_kcp")], ["wss", t("link_wss")], ["quic", t("link_quic")]].map(([v, label]) => `<option value="${v}"${(srv.link_transport || "auto") === v ? " selected" : ""}>${esc(label)}</option>`).join("")}</select></label>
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
            modal(`<h2>${esc(t("rotate"))}</h2>
              <p class="hint">${esc(t("rotate_note"))}</p>
              <pre id="cmd-rot">${esc(r.install || "")}</pre>
              <div class="cmd-actions"><button class="btn primary" data-copy="#cmd-rot">${esc(t("copy"))}</button></div>`);
            await refresh();
            return;
          }
          if (act === "delete") {
            const srv = (S.state.servers || []).find((x) => x.id === id) || {};
            if (!confirm(t("delete_server_confirm").replace("{name}", srv.name || id))) return;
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
    const exitSel = document.getElementById("t-exit");
    if (exitSel && servers.length >= 2) exitSel.value = servers[1].id;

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
        modal(`<h2>${esc(t("preflight"))}</h2><pre>${esc(renderPreflight(r && r.checks) || t("no_data"))}</pre>`);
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
        err.textContent = t("entry_exit_same");
        err.hidden = false;
        return;
      }
      try {
        const created = await api("POST", "/api/tunnels", draft);
        toast(t("create_tunnel"), "ok");
        await refresh();
        const cid = (created && created.id) || ((S.state.tunnels || []).find((x) => x.name === draft.name) || {}).id;
        if (cid) {
          const up = await waitForUp(cid, 30);
          if (up) { toast(t("wait_up"), "ok"); await refresh(); }
          else {
            offerRollback(t("wait_failed"), t("rollback_create_msg"), async () => {
              await api("DELETE", `/api/tunnels/${encodeURIComponent(cid)}`);
              toast(t("rollback_done"), "ok");
              await refresh();
            });
          }
        }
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
          <p class="hint">${esc(t("backup_contents"))}</p>
          <form id="backup-form">
            <label class="field"><span>${esc(t("password"))}<small>${esc(t("backup_pass_hint"))}</small></span><input type="password" id="bpass" dir="ltr" minlength="12" required></label>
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
                <input id="acme-on" type="checkbox" ${settings.panel_acme === "1" ? "checked" : ""}></label>
              <label class="field"><span>${esc(t("speedtest"))}</span>
                <input id="sp-enabled" type="checkbox" ${settings.speedtest_enabled === "1" ? "checked" : ""}></label>
            </div>
            <p class="hint">${esc(t("empty_off"))}</p>
            <button class="btn primary" type="submit">${esc(t("save"))}</button>
          </form>
        </section>

        <section class="card">
          <h2>${esc(t("telegram"))}</h2>
          <p class="hint">${esc(t("telegram_lead"))}</p>
          <form id="tg-form">
            <label class="field"><span>${esc(t("token"))}<small>${esc(t("tg_token_keep"))}</small></span>
              <input id="tg-token" dir="ltr" autocomplete="off" placeholder="${esc(settings.telegram_token || "")}"></label>
            <div class="row">
              <label class="field"><span>${esc(t("admins"))}</span>
                <input id="tg-admins" dir="ltr" value="${esc(settings.telegram_admins || "")}" placeholder="-100123456789"></label>
              <label class="field"><span>${esc(t("proxy"))}</span>
                <input id="tg-proxy" dir="ltr" value="${esc(settings.telegram_proxy || "")}" placeholder="socks5://127.0.0.1:1080"></label>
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
          const n = (res && res.queued) ?? 0;
          toast(t("update_agents_queued").replace("{n}", String(n)), "ok");
        }
      } catch (e) {
        toast(e.message, "error");
      }
    };
    document.getElementById("upd-check").addEventListener("click", () => runUpdateCheck());
    document.getElementById("upd-panel").addEventListener("click", () => runUpdateApply("panel"));
    document.getElementById("upd-agents").addEventListener("click", () => runUpdateApply("agents"));
    document.getElementById("dl-install").addEventListener("click", () => {
      if (!settings.installer_url) { toast(t("no_installer_link"), "error"); return; }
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

    const loadSessions = async () => {
      const box = document.getElementById("session-list");
      if (!box) return;
      try {
        const list = await api("GET", "/api/sessions");
        box.innerHTML = (list || []).map((sv) => `<p>${esc(sv.ua || sv.user_agent || "session")} · ${esc(when(sv.created_at || sv.at))}${sv.current ? ` <span class="badge up">${esc(t("current_session"))}</span>` : ` <button class="btn small" type="button" data-sess="${esc(sv.id)}">${esc(t("revoke"))}</button>`}</p>`).join("") || "—";
        box.querySelectorAll("[data-sess]").forEach((b) => b.addEventListener("click", async () => {
          try { await api("DELETE", `/api/sessions/${encodeURIComponent(b.dataset.sess)}`); await loadSessions(); }
          catch (e) { toast(e.message, "error"); }
        }));
      } catch { /* ignore */ }
    };
    loadSessions();
  }

  // ---- manage -----------------------------------------------------------
  // BackPack's Manage tab: everything that is not a tunnel list or a
  // test — servers, private networks, usage and all panel settings, on
  // one page. Each section is rendered by its existing view function
  // into its own container (they set innerHTML on the container and wire
  // by id, which works because the containers are in the document).
  async function viewManage(main) {
    // A1: Manage fetches /api/settings + /api/usage. Rebuilding it on every
    // 3 s SSE push would re-fetch both and wipe the forms inside, so the
    // settings/usage sections render once; later paints only refresh the
    // state-driven servers/networks sections.
    const existing = document.getElementById("mg-servers");
    if (existing && existing.innerHTML.trim()) {
      viewServers(existing);
      const nets = document.getElementById("mg-networks");
      if (nets) viewNetworks(nets);
      return;
    }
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
          <thead><tr><th>${esc(t("name"))}</th><th>${esc(t("kind"))}</th><th>${esc(t("mtu"))}</th><th>${esc(t("endpoints"))}</th>
            <th>${esc(t("status"))}</th><th>${esc(t("actions"))}</th></tr></thead>
          <tbody>${nets.map((n) => {
            const ns = n.status || {};
            const cls = ns.state === "up" ? "up" : ns.state === "error" ? "down" : "off";
            const label = ns.state === "up" ? t("link_up") : ns.state === "error" ? t("link_error") : t("link_down");
            return `<tr>
              <td>${esc(n.name)}</td>
              <td dir="ltr">${esc(n.kind)}${n.vni ? ` · vni ${esc(n.vni)}` : ""}</td>
              <td dir="ltr">${n.mtu ? esc(n.mtu) : "—"}</td>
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
            modal(`<h2>${esc(t("linktest"))} · ${esc(n.name)}</h2>${renderLinktest(lt)}`);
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

  async function pollCommand(id, ms, token) {
    const end = Date.now() + (ms || 90000);
    while (Date.now() < end) {
      if (token && token.cancelled) throw new Error(t("st_cancelled"));
      const c = await api("GET", `/api/commands/${encodeURIComponent(id)}`);
      if (c.done) return c;
      await new Promise((r) => setTimeout(r, 500));
    }
    throw new Error(t("poll_timeout"));
  }

  // Speed-test presets (caps verified in api.go handleSpeedtest: streams <= 16,
  // seconds <= 30). The fields stay editable: that is the Custom option.
  const SP_PRESETS = [
    { id: "quick", streams: 2, seconds: 5 },
    { id: "standard", streams: 4, seconds: 10 },
    { id: "max", streams: 16, seconds: 30 },
  ];
  // Benchmark carriers: every concrete carrier (auto is not a carrier).
  const BENCH_TRANSPORTS = ["tcp", "tcpmux", "ws", "wss", "ws-mux", "wss-mux", "quic", "kcp", "udp-kcp-fec", "udp", "pck", "stealth", "paqet", "xdi", "ip-spoof"];

  function speedResultHTML(res) {
    const samples = res.samples_ms || [];
    const max = Math.max(1, ...samples);
    const bars = samples.map((v, i) => {
      const bh = Math.max(1, Math.round((v / max) * 90));
      return `<rect x="${i * (300 / Math.max(1, samples.length))}" y="${100 - bh}" width="${Math.max(1, 300 / Math.max(1, samples.length) - 1)}" height="${bh}"></rect>`;
    }).join("");
    return `
      <div class="grid cols-3">
        <div class="card stat"><span class="label">${esc(t("mbps"))}</span><strong dir="ltr">${esc((res.mbps || 0).toFixed(1))}</strong></div>
        <div class="card stat"><span class="label">${esc(t("best"))}</span><strong dir="ltr">${esc((res.best_mbps || 0).toFixed(1))}</strong></div>
        <div class="card stat"><span class="label">${esc(t("p95"))}</span><strong dir="ltr">${esc((res.p95_mbps || 0).toFixed(1))}</strong></div>
      </div>
      <p class="hint">${esc(t("rtt"))}: ${esc((res.rtt_ms || 0).toFixed(1))} ${esc(t("ms_word"))} · ${esc(t("loss"))}: ${esc((res.loss_pct || 0).toFixed(1))}% · ${esc(res.streams)} ${esc(t("streams_word"))} · ${esc(bytes(res.bytes))}</p>
      <svg class="spark" viewBox="0 0 300 100" role="img" aria-label="${esc(t("nav_speedtest"))}">${bars}</svg>`;
  }

  function viewSpeedtest(main) {
    const tunnels = (S.state.tunnels || []).filter((x) => x.enabled !== false);
    const saved = S.lastSpeedtest;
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
          <div class="row-actions">
            ${SP_PRESETS.map((p) => `<button class="btn small" type="button" data-preset="${p.id}">${esc(t("preset_" + p.id))}</button>`).join("")}
            <button class="btn small" type="button" data-preset="custom">${esc(t("preset_custom"))}</button>
          </div>
          <div class="row-actions mt">
            <button class="btn primary" type="submit">${esc(t("start_test"))}</button>
            <button class="btn danger" type="button" id="sp-stop" hidden>${esc(t("st_stop"))}</button>
          </div>
        </form>
        <div id="sp-out" class="mt" aria-live="polite">${saved ? speedResultHTML(saved.res) : ""}</div>` : `<p class="hint">${esc(t("no_tunnels"))}</p>`}
      </section>
      ${tunnels.length ? `<section class="card mt">
        <h2>${esc(t("bench_title"))}</h2>
        <p class="hint">${esc(t("bench_lead"))}</p>
        <div class="row-actions">
          <button class="btn" type="button" id="bench-start">${esc(t("bench_start"))}</button>
          <button class="btn danger" type="button" id="bench-cancel" hidden>${esc(t("bench_cancel"))}</button>
        </div>
        <div id="bench-out" class="mt" aria-live="polite">${benchHTML()}</div>
      </section>` : ""}`;

    const form = document.getElementById("sp-form");
    if (form) {
      form.querySelectorAll("[data-preset]").forEach((b) => b.addEventListener("click", () => {
        const p = SP_PRESETS.find((v) => v.id === b.dataset.preset);
        if (!p) return; // Custom: keep the fields as they are.
        document.getElementById("sp-streams").value = p.streams;
        document.getElementById("sp-seconds").value = p.seconds;
      }));
      form.addEventListener("submit", async (ev) => {
        ev.preventDefault();
        const id = document.getElementById("sp-tunnel").value;
        const streams = Math.min(16, Math.max(1, Number(document.getElementById("sp-streams").value) || 4));
        const seconds = Math.min(30, Math.max(3, Number(document.getElementById("sp-seconds").value) || 10));
        await runSpeedtest(id, streams, seconds);
      });
      const stopBtn = document.getElementById("sp-stop");
      if (stopBtn) stopBtn.addEventListener("click", () => { if (S._spToken) S._spToken.cancelled = true; });
      if (S.autorun) {
        S.autorun = false;
        setTimeout(() => {
          const f = document.getElementById("sp-form");
          if (f && S.view === "test") {
            if (f.requestSubmit) f.requestSubmit();
            else {
              const id = document.getElementById("sp-tunnel").value;
              runSpeedtest(id, 4, 10);
            }
          }
        }, 0);
      }
    }
    const benchBtn = document.getElementById("bench-start");
    if (benchBtn) benchBtn.addEventListener("click", () => {
      const sel = document.getElementById("sp-tunnel");
      if (sel) runBenchmark(sel.value);
    });
    const benchCancel = document.getElementById("bench-cancel");
    if (benchCancel) benchCancel.addEventListener("click", () => { if (S._benchToken) S._benchToken.cancelled = true; });
    wireBenchUse(document.getElementById("bench-out"));
  }

  // One speed-test run. S.testing blocks SSE repaints while it runs, so the
  // result element is not rebuilt mid-test; the result is also kept in
  // S.lastSpeedtest (+ localStorage) and re-rendered on every Test paint.
  async function runSpeedtest(id, streams, seconds) {
    const out = document.getElementById("sp-out");
    const stopBtn = document.getElementById("sp-stop");
    S.testing = true;
    S._spToken = { cancelled: false };
    if (stopBtn) stopBtn.hidden = false;
    if (out) out.innerHTML = `<p class="hint">…</p>`;
    try {
      const r = await api("POST", `/api/tunnels/${encodeURIComponent(id)}/speedtest`, { streams, seconds });
      const c = await pollCommand(r.command, 90000, S._spToken);
      if (typeof c.result === "string" && c.result.startsWith("speedtest failed:")) throw new Error(c.result.replace("speedtest failed:", "").trim());
      const res = JSON.parse(c.result);
      S.lastSpeedtest = { tunnelId: id, res, at: Date.now() };
      try { localStorage.setItem("g7x.lastSpeedtest", JSON.stringify(S.lastSpeedtest)); } catch { /* ignore */ }
      if (out && S.view === "test") out.innerHTML = speedResultHTML(res);
    } catch (e) {
      if (out && S.view === "test") out.innerHTML = `<p class="err">${esc(e.message)}</p>`;
      else toast(e.message, "error");
    }
    S.testing = false;
    if (stopBtn) stopBtn.hidden = true;
    paint(); // the test blocked SSE repaints; catch up (e.g. a tab clicked mid-test)
  }

  function benchHTML() {
    const b = S.benchResults;
    if (!b) return `<p class="hint">${esc(t("bench_no_data"))}</p>`;
    const rows = [...b.rows].sort((a, c) => (c.mbps == null ? -1 : c.mbps) - (a.mbps == null ? -1 : a.mbps));
    return `${b.linktest ? renderLinktest(b.linktest) : ""}
      <div style="overflow:auto"><table>
      <thead><tr><th>#</th><th>${esc(t("transport"))}</th><th>${esc(t("mbps"))}</th><th>${esc(t("rtt"))}</th><th>${esc(t("loss"))}</th><th>${esc(t("date"))}</th><th></th></tr></thead>
      <tbody>${rows.map((r, i) => `<tr>
        <td>${i + 1}${i === 0 && r.mbps != null ? ` · ${esc(t("bench_best"))}` : ""}</td>
        <td dir="ltr">${esc(r.transport)}</td>
        <td dir="ltr">${r.mbps != null ? r.mbps.toFixed(1) : "—"}</td>
        <td dir="ltr">${r.rtt_ms != null ? r.rtt_ms.toFixed(1) : "—"}</td>
        <td dir="ltr">${r.loss_pct != null ? r.loss_pct.toFixed(1) + "%" : "—"}</td>
        <td dir="ltr">${esc(when(r.at))}</td>
        <td>${r.mbps != null ? `<button class="btn small" type="button" data-bench-use="${esc(r.transport)}">${esc(t("bench_use"))}</button>` : ""}</td>
      </tr>`).join("")}</tbody></table></div>
      ${b.cancelled ? `<p class="hint">${esc(t("bench_cancelled"))}</p>` : ""}`;
  }

  function wireBenchUse(root) {
    if (!root) return;
    root.querySelectorAll("[data-bench-use]").forEach((btn) => btn.addEventListener("click", async () => {
      const sel = document.getElementById("sp-tunnel");
      const tid = sel ? sel.value : (S.benchResults && S.benchResults.tunnelId);
      if (!tid) return;
      const cur = (S.state.tunnels || []).find((x) => x.id === tid);
      if (!cur) return;
      try {
        await api("PUT", `/api/tunnels/${encodeURIComponent(tid)}`, tunnelPutBody(cur, { transport: btn.dataset.benchUse }));
        toast(t("edit_saved"), "ok");
        await refresh();
      } catch (e) { toast(e.message, "error"); }
    }));
  }

  // D2: rank every concrete carrier on the selected tunnel, sequentially,
  // with progress + cancel. Each carrier is measured for real: switch the
  // tunnel to it (existing PUT), wait for it to come up, run the existing
  // speedtest command flow (2 streams / 5 s). The original carrier is
  // always restored at the end, even on cancel or error. There is no
  // per-transport linktest endpoint, so the linktest runs once for the
  // pair and its recommendation is shown above the ranking.
  async function runBenchmark(tunnelId) {
    const tun = (S.state.tunnels || []).find((x) => x.id === tunnelId);
    if (!tun) return;
    const out = document.getElementById("bench-out");
    const startBtn = document.getElementById("bench-start");
    const cancelBtn = document.getElementById("bench-cancel");
    S.testing = true;
    S._benchToken = { cancelled: false };
    if (startBtn) startBtn.disabled = true;
    if (cancelBtn) cancelBtn.hidden = false;
    const origTransport = tun.transport;
    let curTransport = origTransport;
    const rows = [];
    let linktest = null;
    try {
      try {
        const entry = (S.state.servers || []).find((sv) => sv.id === tun.entry);
        const exit = (S.state.servers || []).find((sv) => sv.id === tun.exit);
        if (entry && exit && exit.address) {
          const r = await api("POST", "/api/linktest", { server_id: entry.id, host: exit.address.split(":")[0], port: 443, count: 10 });
          const c = await pollCommand(r.command, 60000, S._benchToken);
          linktest = JSON.parse(c.result);
        }
      } catch { /* advisory only; the per-carrier runs still count */ }
      for (let i = 0; i < BENCH_TRANSPORTS.length; i++) {
        const tr = BENCH_TRANSPORTS[i];
        if (S._benchToken.cancelled) break;
        if (out) out.innerHTML = `<p class="hint">${esc(t("bench_running"))}: <span dir="ltr">${esc(tr)}</span> (${i + 1}/${BENCH_TRANSPORTS.length})…</p>`;
        try {
          if (tr !== curTransport) {
            await api("PUT", `/api/tunnels/${encodeURIComponent(tunnelId)}`, tunnelPutBody(tun, { transport: tr }));
            curTransport = tr;
          }
          const up = await waitForUp(tunnelId, 12);
          if (!up) { rows.push({ transport: tr, mbps: null, rtt_ms: null, loss_pct: null, at: new Date().toISOString() }); continue; }
          const r = await api("POST", `/api/tunnels/${encodeURIComponent(tunnelId)}/speedtest`, { streams: 2, seconds: 5 });
          const c = await pollCommand(r.command, 60000, S._benchToken);
          if (typeof c.result === "string" && c.result.startsWith("speedtest failed:")) throw new Error(c.result);
          const res = JSON.parse(c.result);
          rows.push({ transport: tr, mbps: res.mbps, rtt_ms: res.rtt_ms, loss_pct: res.loss_pct, at: new Date().toISOString() });
        } catch (e) {
          if (S._benchToken.cancelled) break;
          rows.push({ transport: tr, mbps: null, rtt_ms: null, loss_pct: null, at: new Date().toISOString() });
        }
      }
    } finally {
      try {
        const cur = (S.state.tunnels || []).find((x) => x.id === tunnelId);
        if (cur && cur.transport !== origTransport) {
          await api("PUT", `/api/tunnels/${encodeURIComponent(tunnelId)}`, tunnelPutBody(cur, { transport: origTransport }));
        }
      } catch { /* restore is best-effort; the user can re-apply by hand */ }
    }
    S.benchResults = { tunnelId, rows, linktest, at: Date.now(), cancelled: !!S._benchToken.cancelled };
    S.testing = false;
    if (startBtn) startBtn.disabled = false;
    if (cancelBtn) cancelBtn.hidden = true;
    await refresh();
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
