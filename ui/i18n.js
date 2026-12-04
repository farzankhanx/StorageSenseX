"use strict";
// StorageSense X — lightweight translation layer.
// The UI is written in English; this file swaps visible text, placeholders and tooltips
// for the chosen language. Keys are the English strings, so anything without a
// translation simply stays in English.
(function () {
  const LANGS = [
    ["en", "English"], ["hi", "हिन्दी"], ["ur", "اردو"], ["ar", "العربية"],
    ["ru", "Русский"], ["es", "Español"], ["fr", "Français"], ["pt", "Português"],
  ];
  const RTL = { ur: 1, ar: 1 };

  // English source strings — every language below follows this exact order.
  const K = [
    "Overview", "Storage", "System", "Dashboard", "Storage Explorer", "Cleaner", "Leftover Folders", "Installed Apps",
    "Startup & Speed", "Drivers", "Settings", "About", "Ready",
    "Your PC storage and health at a glance", "Folder by folder, file by file — see what takes up space",
    "Visible, hidden and unregistered apps — all in one place", "Folders left behind by old apps that waste space",
    "Clean cache, temp files, update files and junk", "Tools to speed up your PC",
    "Hardware drivers — official or not (locked, view only)", "Expert Mode, language and app info", "StorageSense X — free & open source",
    "Drives", "Click a drive to scan it", "Quick wins", "space you can free fast", "Calculating…", "What this tool does",
    "Refresh", "Scan", "Stop", "Up", "Open in Explorer", "Explorer (folder → file)", "Largest files", "File types",
    "Name", "Size", "Modified", "Search apps or publishers…", "Size (largest first)", "Install date (newest first)",
    "All", "Official", "Unofficial", "Suspicious", "Hidden in Settings", "Search folders…", "Speed tools",
    "Search devices or providers…", "Expert Mode", "Language", "Choose the app language. Saved for next time.", "App", "Close app",
    "Three ways to delete", "Recycle Bin", "Permanent", "Force Delete", "Website", "Source code", "Download latest",
    "Report a problem", "Made by", "Good to know", "Entrepreneur & developer · builds free tools for everyday use",
    "A free, open-source storage and app manager for Windows 10 and 11. See exactly what fills your drive, find hidden apps and leftovers, and clean safely.",
    "Works on any Windows 10 / 11 PC or laptop (64-bit). No installation needed.",
    "Everything runs locally on your PC. Nothing is uploaded and nothing is tracked.",
    "Run as administrator for full access to apps, cleaner and repair tools.",
    "The Windows folder and drivers are always protected.", "Free and open source under the MIT License.",
    "Folder-by-folder and file-by-file sizes, largest files and file types.",
    "Visible and hidden apps, Official / Unofficial check and Force Remove.",
    "Old folders left behind after uninstalling that still waste space.",
    "Temp files, caches, update files, browser cache, crash dumps, Windows.old.",
    "Startup apps on/off, power plan, RAM, DNS, drive optimize, SFC repair.",
    "View only (WHQL / official check) — drivers are never deleted.",
    "Clean selected", "Scan again", "Can be cleaned", "Selected", "Free", "Used", "Total storage", "RAM use", "Uptime",
    "Yes", "No", "Cancel", "Close", "Uninstall", "Force Remove", "Open folder", "Nothing found", "Loading…", "Scanning…",
    "Startup apps", "Source", "Official?", "Total", "across all drives", "Model", "User", "Temporary files",
    "Previous Windows", "Hibernation file", "All clean 👌", "Free up RAM", "Total apps", "Total drivers", "Run", "Turn on",
    "— apps that start with Windows (turning them off makes boot faster)",
    "When on, runtimes (Visual C++, .NET), PC-vendor tools and Windows system apps can also be removed. The Windows folder and drivers always stay protected.",
    "Removing the wrong thing in Expert Mode can break other software or PC features. Turn it off when you are done.",
    "Files go to the Recycle Bin — you can restore them if needed. Space is freed when the Recycle Bin is emptied.",
    "Deleted directly, skipping the Recycle Bin. Space is freed instantly.",
    "Scan a drive first", "This folder is empty", "Select something first", "Essential", "Unknown", "Checking", "Unregistered",
  ];

  const T = {
    hi: [
      "अवलोकन", "स्टोरेज", "सिस्टम", "डैशबोर्ड", "स्टोरेज एक्सप्लोरर", "क्लीनर", "बचे हुए फ़ोल्डर", "इंस्टॉल किए गए ऐप्स",
      "स्टार्टअप और स्पीड", "ड्राइवर", "सेटिंग्स", "परिचय", "तैयार",
      "आपके पीसी का स्टोरेज और हेल्थ एक नज़र में", "फ़ोल्डर-दर-फ़ोल्डर, फ़ाइल-दर-फ़ाइल — देखें कौन कितनी जगह ले रहा है",
      "दिखने वाले, छिपे हुए और बिना रजिस्ट्रेशन वाले ऐप्स — सब एक जगह", "पुराने ऐप्स के बचे फ़ोल्डर जो बेकार जगह घेर रहे हैं",
      "कैश, टेम्प फ़ाइलें, अपडेट फ़ाइलें और कचरा साफ़ करें", "पीसी को तेज़ करने के टूल",
      "हार्डवेयर ड्राइवर — आधिकारिक हैं या नहीं (लॉक, सिर्फ़ देखने के लिए)", "एक्सपर्ट मोड, भाषा और ऐप जानकारी", "StorageSense X — मुफ़्त और ओपन सोर्स",
      "ड्राइव", "स्कैन करने के लिए ड्राइव पर क्लिक करें", "जल्दी फ़ायदे", "जल्दी खाली होने वाली जगह", "गणना हो रही है…", "यह टूल क्या करता है",
      "रीफ़्रेश", "स्कैन", "रोकें", "ऊपर", "एक्सप्लोरर में खोलें", "एक्सप्लोरर (फ़ोल्डर → फ़ाइल)", "सबसे बड़ी फ़ाइलें", "फ़ाइल प्रकार",
      "नाम", "साइज़", "बदला गया", "ऐप या पब्लिशर खोजें…", "साइज़ (बड़ा पहले)", "इंस्टॉल तिथि (नया पहले)",
      "सभी", "आधिकारिक", "अनाधिकारिक", "संदिग्ध", "सेटिंग्स में छिपा", "फ़ोल्डर खोजें…", "स्पीड टूल",
      "डिवाइस या प्रोवाइडर खोजें…", "एक्सपर्ट मोड", "भाषा", "ऐप की भाषा चुनें। अगली बार के लिए सेव रहेगी।", "ऐप", "ऐप बंद करें",
      "डिलीट करने के तीन तरीके", "रीसायकल बिन", "स्थायी", "फ़ोर्स डिलीट", "वेबसाइट", "सोर्स कोड", "नया वर्ज़न डाउनलोड करें",
      "समस्या बताएं", "बनाने वाले", "जानने योग्य बातें", "उद्यमी और डेवलपर · रोज़मर्रा के लिए मुफ़्त टूल बनाते हैं",
      "Windows 10 और 11 के लिए मुफ़्त, ओपन-सोर्स स्टोरेज और ऐप मैनेजर। देखें ड्राइव किससे भरी है, छिपे ऐप्स और बचा हुआ डेटा ढूंढें, और सुरक्षित तरीके से साफ़ करें।",
      "किसी भी Windows 10 / 11 पीसी या लैपटॉप (64-bit) पर चलता है। इंस्टॉल करने की ज़रूरत नहीं।",
      "सब कुछ आपके पीसी पर ही चलता है। कुछ भी अपलोड या ट्रैक नहीं होता।",
      "ऐप्स, क्लीनर और रिपेयर टूल के पूरे एक्सेस के लिए एडमिनिस्ट्रेटर के रूप में चलाएं।",
      "Windows फ़ोल्डर और ड्राइवर हमेशा सुरक्षित रहते हैं।", "MIT लाइसेंस के तहत मुफ़्त और ओपन सोर्स।",
      "फ़ोल्डर-दर-फ़ोल्डर और फ़ाइल-दर-फ़ाइल साइज़, सबसे बड़ी फ़ाइलें और फ़ाइल प्रकार।",
      "दिखने वाले और छिपे ऐप्स, आधिकारिक / अनाधिकारिक जांच और फ़ोर्स रिमूव।",
      "अनइंस्टॉल के बाद बचे पुराने फ़ोल्डर जो अब भी जगह घेर रहे हैं।",
      "टेम्प फ़ाइलें, कैश, अपडेट फ़ाइलें, ब्राउज़र कैश, क्रैश डंप, Windows.old।",
      "स्टार्टअप ऐप्स चालू/बंद, पावर प्लान, RAM, DNS, ड्राइव ऑप्टिमाइज़, SFC रिपेयर।",
      "सिर्फ़ देखने के लिए (WHQL / आधिकारिक जांच) — ड्राइवर कभी डिलीट नहीं होते।",
      "चुने हुए साफ़ करें", "फिर से स्कैन करें", "साफ़ हो सकता है", "चुना गया", "खाली", "इस्तेमाल", "कुल स्टोरेज", "RAM इस्तेमाल", "चालू समय",
      "हाँ", "नहीं", "रद्द करें", "बंद करें", "अनइंस्टॉल", "फ़ोर्स रिमूव", "फ़ोल्डर खोलें", "कुछ नहीं मिला", "लोड हो रहा है…", "स्कैन हो रहा है…",
      "स्टार्टअप ऐप्स", "स्रोत", "आधिकारिक?", "कुल", "सभी ड्राइव मिलाकर", "मॉडल", "यूज़र", "अस्थायी फ़ाइलें",
      "पुराना Windows", "हाइबरनेशन फ़ाइल", "सब साफ़ है 👌", "RAM खाली करें", "कुल ऐप्स", "कुल ड्राइवर", "चलाएं", "चालू करें",
      "— जो ऐप्स Windows के साथ शुरू होते हैं (बंद करने से बूट तेज़ होता है)",
      "चालू करने पर रनटाइम (Visual C++, .NET), पीसी कंपनी के टूल और Windows सिस्टम ऐप्स भी हटाए जा सकते हैं। Windows फ़ोल्डर और ड्राइवर हमेशा सुरक्षित रहते हैं।",
      "एक्सपर्ट मोड में गलत चीज़ हटाने से दूसरे सॉफ़्टवेयर या पीसी फ़ीचर बंद हो सकते हैं। काम पूरा होते ही बंद कर दें।",
      "फ़ाइलें रीसायकल बिन में जाती हैं — ज़रूरत हो तो वापस ला सकते हैं। रीसायकल बिन खाली करने पर जगह खाली होती है।",
      "सीधे डिलीट, रीसायकल बिन में नहीं जाता। जगह तुरंत खाली।",
      "पहले किसी ड्राइव को स्कैन करें", "यह फ़ोल्डर खाली है", "पहले कुछ चुनें", "ज़रूरी", "अज्ञात", "जांच हो रही है", "अपंजीकृत",
    ],
    ur: [
      "جائزہ", "اسٹوریج", "سسٹم", "ڈیش بورڈ", "اسٹوریج ایکسپلورر", "کلینر", "بچے ہوئے فولڈر", "انسٹال شدہ ایپس",
      "اسٹارٹ اپ اور اسپیڈ", "ڈرائیورز", "ترتیبات", "تعارف", "تیار",
      "آپ کے پی سی کا اسٹوریج اور صحت ایک نظر میں", "فولڈر بہ فولڈر، فائل بہ فائل — دیکھیں کیا کتنی جگہ لے رہا ہے",
      "نظر آنے والی، چھپی ہوئی اور غیر رجسٹرڈ ایپس — سب ایک جگہ", "پرانی ایپس کے بچے فولڈر جو فضول جگہ گھیر رہے ہیں",
      "کیش، عارضی فائلیں، اپڈیٹ فائلیں اور کچرا صاف کریں", "پی سی کو تیز کرنے کے ٹولز",
      "ہارڈویئر ڈرائیورز — آفیشل ہیں یا نہیں (مقفل، صرف دیکھنے کے لیے)", "ایکسپرٹ موڈ، زبان اور ایپ کی معلومات", "StorageSense X — مفت اور اوپن سورس",
      "ڈرائیوز", "اسکین کے لیے ڈرائیو پر کلک کریں", "فوری فائدے", "جلد خالی ہونے والی جگہ", "حساب ہو رہا ہے…", "یہ ٹول کیا کرتا ہے",
      "ریفریش", "اسکین", "روکیں", "اوپر", "ایکسپلورر میں کھولیں", "ایکسپلورر (فولڈر ← فائل)", "سب سے بڑی فائلیں", "فائل کی اقسام",
      "نام", "سائز", "تبدیلی", "ایپ یا پبلشر تلاش کریں…", "سائز (بڑا پہلے)", "انسٹال کی تاریخ (نیا پہلے)",
      "سب", "آفیشل", "غیر آفیشل", "مشکوک", "ترتیبات میں چھپا", "فولڈر تلاش کریں…", "اسپیڈ ٹولز",
      "ڈیوائس یا پرووائیڈر تلاش کریں…", "ایکسپرٹ موڈ", "زبان", "ایپ کی زبان منتخب کریں۔ اگلی بار کے لیے محفوظ رہے گی۔", "ایپ", "ایپ بند کریں",
      "ڈیلیٹ کرنے کے تین طریقے", "ری سائیکل بن", "مستقل", "فورس ڈیلیٹ", "ویب سائٹ", "سورس کوڈ", "تازہ ترین ڈاؤن لوڈ کریں",
      "مسئلہ رپورٹ کریں", "بنانے والے", "جاننے کی باتیں", "کاروباری اور ڈویلپر · روزمرہ کے لیے مفت ٹولز بناتے ہیں",
      "Windows 10 اور 11 کے لیے مفت، اوپن سورس اسٹوریج اور ایپ مینیجر۔ دیکھیں ڈرائیو کس چیز سے بھری ہے، چھپی ایپس اور بچا ہوا ڈیٹا تلاش کریں، اور محفوظ طریقے سے صاف کریں۔",
      "کسی بھی Windows 10 / 11 پی سی یا لیپ ٹاپ (64-bit) پر چلتا ہے۔ انسٹالیشن کی ضرورت نہیں۔",
      "سب کچھ آپ کے پی سی پر ہی چلتا ہے۔ کچھ اپلوڈ یا ٹریک نہیں ہوتا۔",
      "ایپس، کلینر اور مرمت کے ٹولز تک مکمل رسائی کے لیے ایڈمنسٹریٹر کے طور پر چلائیں۔",
      "Windows فولڈر اور ڈرائیورز ہمیشہ محفوظ رہتے ہیں۔", "MIT لائسنس کے تحت مفت اور اوپن سورس۔",
      "فولڈر بہ فولڈر اور فائل بہ فائل سائز، سب سے بڑی فائلیں اور فائل کی اقسام۔",
      "نظر آنے والی اور چھپی ایپس، آفیشل / غیر آفیشل جانچ اور فورس ریموو۔",
      "ان انسٹال کے بعد بچے پرانے فولڈر جو اب بھی جگہ گھیر رہے ہیں۔",
      "عارضی فائلیں، کیش، اپڈیٹ فائلیں، براؤزر کیش، کریش ڈمپ، Windows.old۔",
      "اسٹارٹ اپ ایپس آن/آف، پاور پلان، RAM، DNS، ڈرائیو آپٹیمائز، SFC مرمت۔",
      "صرف دیکھنے کے لیے (WHQL / آفیشل جانچ) — ڈرائیورز کبھی ڈیلیٹ نہیں ہوتے۔",
      "منتخب صاف کریں", "دوبارہ اسکین کریں", "صاف ہو سکتا ہے", "منتخب", "خالی", "استعمال شدہ", "کل اسٹوریج", "RAM استعمال", "چلنے کا وقت",
      "ہاں", "نہیں", "منسوخ", "بند کریں", "ان انسٹال", "فورس ریموو", "فولڈر کھولیں", "کچھ نہیں ملا", "لوڈ ہو رہا ہے…", "اسکین ہو رہا ہے…",
      "اسٹارٹ اپ ایپس", "ماخذ", "آفیشل؟", "کل", "تمام ڈرائیوز ملا کر", "ماڈل", "صارف", "عارضی فائلیں",
      "پرانا Windows", "ہائبرنیشن فائل", "سب صاف ہے 👌", "RAM خالی کریں", "کل ایپس", "کل ڈرائیورز", "چلائیں", "آن کریں",
      "— وہ ایپس جو Windows کے ساتھ شروع ہوتی ہیں (بند کرنے سے بوٹ تیز ہوتا ہے)",
      "آن کرنے پر رن ٹائمز (Visual C++، .NET)، پی سی کمپنی کے ٹولز اور Windows سسٹم ایپس بھی ہٹائی جا سکتی ہیں۔ Windows فولڈر اور ڈرائیورز ہمیشہ محفوظ رہتے ہیں۔",
      "ایکسپرٹ موڈ میں غلط چیز ہٹانے سے دوسرے سافٹ ویئر یا پی سی فیچرز بند ہو سکتے ہیں۔ کام ختم ہوتے ہی بند کر دیں۔",
      "فائلیں ری سائیکل بن میں جاتی ہیں — ضرورت ہو تو واپس لا سکتے ہیں۔ ری سائیکل بن خالی کرنے پر جگہ خالی ہوتی ہے۔",
      "براہ راست ڈیلیٹ، ری سائیکل بن میں نہیں جاتا۔ جگہ فوراً خالی۔",
      "پہلے کسی ڈرائیو کو اسکین کریں", "یہ فولڈر خالی ہے", "پہلے کچھ منتخب کریں", "ضروری", "نامعلوم", "جانچ ہو رہی ہے", "غیر رجسٹرڈ",
    ],
    ar: [
      "نظرة عامة", "التخزين", "النظام", "لوحة التحكم", "مستكشف التخزين", "المنظّف", "المجلدات المتبقية", "التطبيقات المثبّتة",
      "بدء التشغيل والسرعة", "التعريفات", "الإعدادات", "حول", "جاهز",
      "تخزين جهازك وحالته في لمحة", "مجلدًا بمجلد وملفًا بملف — اعرف ما الذي يشغل المساحة",
      "التطبيقات الظاهرة والمخفية وغير المسجّلة — في مكان واحد", "مجلدات خلّفتها تطبيقات قديمة وتهدر المساحة",
      "نظّف ذاكرة التخزين المؤقت والملفات المؤقتة وملفات التحديث والمخلفات", "أدوات لتسريع جهازك",
      "تعريفات العتاد — رسمية أم لا (مقفلة، للعرض فقط)", "وضع الخبير واللغة ومعلومات التطبيق", "StorageSense X — مجاني ومفتوح المصدر",
      "الأقراص", "انقر على قرص لفحصه", "مكاسب سريعة", "مساحة يمكنك تحريرها بسرعة", "جارٍ الحساب…", "ماذا تفعل هذه الأداة",
      "تحديث", "فحص", "إيقاف", "أعلى", "فتح في المستكشف", "المستكشف (مجلد ← ملف)", "أكبر الملفات", "أنواع الملفات",
      "الاسم", "الحجم", "آخر تعديل", "ابحث عن تطبيق أو ناشر…", "الحجم (الأكبر أولًا)", "تاريخ التثبيت (الأحدث أولًا)",
      "الكل", "رسمي", "غير رسمي", "مشبوه", "مخفي في الإعدادات", "ابحث عن مجلد…", "أدوات السرعة",
      "ابحث عن جهاز أو مزوّد…", "وضع الخبير", "اللغة", "اختر لغة التطبيق. سيتم حفظها للمرة القادمة.", "التطبيق", "إغلاق التطبيق",
      "ثلاث طرق للحذف", "سلة المحذوفات", "حذف نهائي", "حذف قسري", "الموقع", "الشيفرة المصدرية", "تنزيل أحدث إصدار",
      "الإبلاغ عن مشكلة", "من إعداد", "معلومات مفيدة", "رائد أعمال ومطوّر · يصنع أدوات مجانية للاستخدام اليومي",
      "مدير تخزين وتطبيقات مجاني ومفتوح المصدر لنظامي Windows 10 و11. اعرف ما يملأ قرصك، واعثر على التطبيقات المخفية والبقايا، ونظّف بأمان.",
      "يعمل على أي جهاز Windows 10 / 11 مكتبي أو محمول (64-bit). لا يحتاج إلى تثبيت.",
      "كل شيء يعمل محليًا على جهازك. لا يُرفع أي شيء ولا يتم تتبّع أي شيء.",
      "شغّله كمسؤول للوصول الكامل إلى التطبيقات والمنظّف وأدوات الإصلاح.",
      "مجلد Windows والتعريفات محميّة دائمًا.", "مجاني ومفتوح المصدر بموجب رخصة MIT.",
      "أحجام المجلدات والملفات، وأكبر الملفات، وأنواع الملفات.",
      "التطبيقات الظاهرة والمخفية، فحص رسمي / غير رسمي، والإزالة القسرية.",
      "مجلدات قديمة بقيت بعد إلغاء التثبيت وما زالت تهدر المساحة.",
      "الملفات المؤقتة، ذاكرة التخزين المؤقت، ملفات التحديث، ذاكرة المتصفح، ملفات الأعطال، Windows.old.",
      "تشغيل/إيقاف تطبيقات البدء، خطة الطاقة، RAM، DNS، تحسين القرص، إصلاح SFC.",
      "للعرض فقط (فحص WHQL / رسمي) — لا تُحذف التعريفات أبدًا.",
      "تنظيف المحدد", "إعادة الفحص", "قابل للتنظيف", "المحدد", "متاح", "مستخدم", "إجمالي التخزين", "استخدام RAM", "مدة التشغيل",
      "نعم", "لا", "إلغاء", "إغلاق", "إلغاء التثبيت", "إزالة قسرية", "فتح المجلد", "لم يُعثر على شيء", "جارٍ التحميل…", "جارٍ الفحص…",
      "تطبيقات بدء التشغيل", "المصدر", "رسمي؟", "الإجمالي", "في جميع الأقراص", "الطراز", "المستخدم", "الملفات المؤقتة",
      "Windows السابق", "ملف السبات", "كل شيء نظيف 👌", "تحرير RAM", "إجمالي التطبيقات", "إجمالي التعريفات", "تشغيل", "تفعيل",
      "— تطبيقات تبدأ مع Windows (إيقافها يسرّع الإقلاع)",
      "عند التفعيل يمكن أيضًا إزالة بيئات التشغيل (Visual C++، .NET) وأدوات الشركة المصنعة وتطبيقات نظام Windows. يبقى مجلد Windows والتعريفات محميين دائمًا.",
      "إزالة شيء خاطئ في وضع الخبير قد تعطّل برامج أخرى أو ميزات الجهاز. أوقفه عند الانتهاء.",
      "تنتقل الملفات إلى سلة المحذوفات — يمكنك استعادتها عند الحاجة. تتحرر المساحة عند إفراغ السلة.",
      "حذف مباشر دون المرور بسلة المحذوفات. تتحرر المساحة فورًا.",
      "افحص قرصًا أولًا", "هذا المجلد فارغ", "اختر شيئًا أولًا", "أساسي", "غير معروف", "جارٍ التحقق", "غير مسجّل",
    ],
    ru: [
      "Обзор", "Хранилище", "Система", "Панель", "Обозреватель диска", "Очистка", "Остаточные папки", "Установленные программы",
      "Автозагрузка и скорость", "Драйверы", "Настройки", "О программе", "Готово",
      "Хранилище и состояние ПК с первого взгляда", "Папка за папкой, файл за файлом — что занимает место",
      "Видимые, скрытые и незарегистрированные программы — всё в одном месте", "Папки, оставшиеся от старых программ и занимающие место",
      "Очистка кэша, временных файлов, файлов обновлений и мусора", "Инструменты для ускорения ПК",
      "Драйверы оборудования — официальные или нет (заблокировано, только просмотр)", "Режим эксперта, язык и сведения о программе", "StorageSense X — бесплатно и с открытым кодом",
      "Диски", "Нажмите на диск, чтобы просканировать", "Быстрая выгода", "место, которое можно быстро освободить", "Подсчёт…", "Что умеет программа",
      "Обновить", "Сканировать", "Стоп", "Вверх", "Открыть в Проводнике", "Обозреватель (папка → файл)", "Самые большие файлы", "Типы файлов",
      "Имя", "Размер", "Изменён", "Поиск программ или издателей…", "Размер (сначала большие)", "Дата установки (сначала новые)",
      "Все", "Официальные", "Неофициальные", "Подозрительные", "Скрыто в Параметрах", "Поиск папок…", "Инструменты скорости",
      "Поиск устройств или поставщиков…", "Режим эксперта", "Язык", "Выберите язык программы. Он сохранится.", "Программа", "Закрыть программу",
      "Три способа удаления", "Корзина", "Безвозвратно", "Принудительно", "Сайт", "Исходный код", "Скачать последнюю версию",
      "Сообщить о проблеме", "Автор", "Полезно знать", "Предприниматель и разработчик · создаёт бесплатные инструменты на каждый день",
      "Бесплатный менеджер хранилища и программ с открытым кодом для Windows 10 и 11. Узнайте, чем заполнен диск, найдите скрытые программы и остатки и безопасно очистите систему.",
      "Работает на любом ПК или ноутбуке с Windows 10 / 11 (64-bit). Установка не нужна.",
      "Всё работает локально на вашем ПК. Ничего не загружается и не отслеживается.",
      "Запустите от имени администратора для полного доступа к программам, очистке и восстановлению.",
      "Папка Windows и драйверы всегда защищены.", "Бесплатно и с открытым кодом по лицензии MIT.",
      "Размеры папок и файлов, самые большие файлы и типы файлов.",
      "Видимые и скрытые программы, проверка официальности и принудительное удаление.",
      "Старые папки, оставшиеся после удаления и всё ещё занимающие место.",
      "Временные файлы, кэш, файлы обновлений, кэш браузеров, дампы сбоев, Windows.old.",
      "Автозагрузка вкл/выкл, схема питания, RAM, DNS, оптимизация диска, восстановление SFC.",
      "Только просмотр (проверка WHQL) — драйверы никогда не удаляются.",
      "Очистить выбранное", "Сканировать снова", "Можно очистить", "Выбрано", "Свободно", "Занято", "Всего места", "Загрузка RAM", "Время работы",
      "Да", "Нет", "Отмена", "Закрыть", "Удалить", "Принудительно удалить", "Открыть папку", "Ничего не найдено", "Загрузка…", "Сканирование…",
      "Автозагрузка", "Источник", "Официальная?", "Всего", "на всех дисках", "Модель", "Пользователь", "Временные файлы",
      "Предыдущая Windows", "Файл гибернации", "Всё чисто 👌", "Освободить RAM", "Всего программ", "Всего драйверов", "Запустить", "Включить",
      "— программы, запускающиеся вместе с Windows (их отключение ускоряет загрузку)",
      "Во включённом режиме можно удалять также среды выполнения (Visual C++, .NET), утилиты производителя ПК и системные приложения Windows. Папка Windows и драйверы всегда защищены.",
      "Удаление не того компонента в режиме эксперта может нарушить работу других программ или функций ПК. Выключите его после работы.",
      "Файлы попадают в Корзину — при необходимости их можно восстановить. Место освобождается после очистки Корзины.",
      "Удаление сразу, минуя Корзину. Место освобождается мгновенно.",
      "Сначала просканируйте диск", "Папка пуста", "Сначала выберите что-нибудь", "Важное", "Неизвестно", "Проверка", "Не зарегистрировано",
    ],
    es: [
      "Resumen", "Almacenamiento", "Sistema", "Panel", "Explorador de almacenamiento", "Limpiador", "Carpetas sobrantes", "Apps instaladas",
      "Inicio y velocidad", "Controladores", "Ajustes", "Acerca de", "Listo",
      "El almacenamiento y estado de tu PC de un vistazo", "Carpeta por carpeta, archivo por archivo — mira qué ocupa espacio",
      "Apps visibles, ocultas y sin registrar — todo en un lugar", "Carpetas que dejaron apps antiguas y desperdician espacio",
      "Limpia caché, archivos temporales, archivos de actualización y basura", "Herramientas para acelerar tu PC",
      "Controladores de hardware — oficiales o no (bloqueados, solo lectura)", "Modo experto, idioma e información", "StorageSense X — gratis y de código abierto",
      "Unidades", "Haz clic en una unidad para analizarla", "Ganancias rápidas", "espacio que puedes liberar rápido", "Calculando…", "Qué hace esta herramienta",
      "Actualizar", "Analizar", "Detener", "Subir", "Abrir en el Explorador", "Explorador (carpeta → archivo)", "Archivos más grandes", "Tipos de archivo",
      "Nombre", "Tamaño", "Modificado", "Buscar apps o editores…", "Tamaño (mayor primero)", "Fecha de instalación (reciente primero)",
      "Todo", "Oficial", "No oficial", "Sospechosa", "Oculta en Ajustes", "Buscar carpetas…", "Herramientas de velocidad",
      "Buscar dispositivos o proveedores…", "Modo experto", "Idioma", "Elige el idioma de la app. Se guarda para la próxima vez.", "App", "Cerrar app",
      "Tres formas de eliminar", "Papelera de reciclaje", "Permanente", "Eliminación forzada", "Sitio web", "Código fuente", "Descargar la última",
      "Informar un problema", "Creado por", "Bueno saber", "Emprendedor y desarrollador · crea herramientas gratuitas para el día a día",
      "Un gestor de almacenamiento y apps gratuito y de código abierto para Windows 10 y 11. Descubre qué llena tu disco, encuentra apps ocultas y restos, y limpia con seguridad.",
      "Funciona en cualquier PC o portátil con Windows 10 / 11 (64-bit). No requiere instalación.",
      "Todo se ejecuta localmente en tu PC. No se sube ni se rastrea nada.",
      "Ejecútalo como administrador para acceso completo a apps, limpiador y reparación.",
      "La carpeta de Windows y los controladores siempre están protegidos.", "Gratis y de código abierto bajo la licencia MIT.",
      "Tamaños por carpeta y por archivo, archivos más grandes y tipos de archivo.",
      "Apps visibles y ocultas, verificación oficial / no oficial y eliminación forzada.",
      "Carpetas antiguas que quedaron tras desinstalar y aún ocupan espacio.",
      "Temporales, cachés, archivos de actualización, caché del navegador, volcados, Windows.old.",
      "Apps de inicio on/off, plan de energía, RAM, DNS, optimizar unidad, reparación SFC.",
      "Solo lectura (verificación WHQL / oficial) — los controladores nunca se eliminan.",
      "Limpiar seleccionados", "Analizar de nuevo", "Se puede limpiar", "Seleccionado", "Libre", "Usado", "Almacenamiento total", "Uso de RAM", "Tiempo encendido",
      "Sí", "No", "Cancelar", "Cerrar", "Desinstalar", "Eliminación forzada", "Abrir carpeta", "No se encontró nada", "Cargando…", "Analizando…",
      "Apps de inicio", "Origen", "¿Oficial?", "Total", "en todas las unidades", "Modelo", "Usuario", "Archivos temporales",
      "Windows anterior", "Archivo de hibernación", "Todo limpio 👌", "Liberar RAM", "Total de apps", "Total de controladores", "Ejecutar", "Activar",
      "— apps que arrancan con Windows (desactivarlas acelera el inicio)",
      "Al activarlo también se pueden quitar runtimes (Visual C++, .NET), herramientas del fabricante y apps del sistema. La carpeta de Windows y los controladores siempre quedan protegidos.",
      "Quitar algo equivocado en modo experto puede romper otro software o funciones del PC. Desactívalo al terminar.",
      "Los archivos van a la Papelera — puedes restaurarlos si hace falta. El espacio se libera al vaciarla.",
      "Se eliminan directamente, sin pasar por la Papelera. El espacio se libera al instante.",
      "Primero analiza una unidad", "Esta carpeta está vacía", "Selecciona algo primero", "Esencial", "Desconocido", "Comprobando", "Sin registrar",
    ],
    fr: [
      "Aperçu", "Stockage", "Système", "Tableau de bord", "Explorateur de stockage", "Nettoyeur", "Dossiers résiduels", "Applications installées",
      "Démarrage et vitesse", "Pilotes", "Paramètres", "À propos", "Prêt",
      "Le stockage et l'état de votre PC en un coup d'œil", "Dossier par dossier, fichier par fichier — voyez ce qui prend de la place",
      "Applications visibles, masquées et non enregistrées — au même endroit", "Dossiers laissés par d'anciennes applications qui gaspillent de l'espace",
      "Nettoyez le cache, les fichiers temporaires, les mises à jour et les déchets", "Outils pour accélérer votre PC",
      "Pilotes matériels — officiels ou non (verrouillés, lecture seule)", "Mode expert, langue et infos", "StorageSense X — gratuit et open source",
      "Lecteurs", "Cliquez sur un lecteur pour l'analyser", "Gains rapides", "espace libérable rapidement", "Calcul…", "Ce que fait cet outil",
      "Actualiser", "Analyser", "Arrêter", "Remonter", "Ouvrir dans l'Explorateur", "Explorateur (dossier → fichier)", "Plus gros fichiers", "Types de fichiers",
      "Nom", "Taille", "Modifié", "Rechercher une application ou un éditeur…", "Taille (plus grand d'abord)", "Date d'installation (récent d'abord)",
      "Tout", "Officielle", "Non officielle", "Suspecte", "Masquée dans Paramètres", "Rechercher un dossier…", "Outils de vitesse",
      "Rechercher un appareil ou fournisseur…", "Mode expert", "Langue", "Choisissez la langue. Elle sera enregistrée.", "Application", "Fermer l'application",
      "Trois façons de supprimer", "Corbeille", "Définitif", "Suppression forcée", "Site web", "Code source", "Télécharger la dernière version",
      "Signaler un problème", "Créé par", "Bon à savoir", "Entrepreneur et développeur · crée des outils gratuits pour le quotidien",
      "Un gestionnaire de stockage et d'applications gratuit et open source pour Windows 10 et 11. Voyez ce qui remplit votre disque, trouvez les applications cachées et les restes, et nettoyez en toute sécurité.",
      "Fonctionne sur tout PC ou portable Windows 10 / 11 (64 bits). Aucune installation requise.",
      "Tout s'exécute localement sur votre PC. Rien n'est envoyé ni suivi.",
      "Exécutez-le en tant qu'administrateur pour un accès complet.",
      "Le dossier Windows et les pilotes sont toujours protégés.", "Gratuit et open source sous licence MIT.",
      "Tailles par dossier et par fichier, plus gros fichiers et types de fichiers.",
      "Applications visibles et masquées, vérification officielle / non officielle et suppression forcée.",
      "Anciens dossiers restés après désinstallation qui gaspillent encore de l'espace.",
      "Fichiers temporaires, caches, mises à jour, cache des navigateurs, vidages, Windows.old.",
      "Applications au démarrage, mode d'alimentation, RAM, DNS, optimisation, réparation SFC.",
      "Lecture seule (vérification WHQL / officielle) — les pilotes ne sont jamais supprimés.",
      "Nettoyer la sélection", "Analyser à nouveau", "Nettoyable", "Sélectionné", "Libre", "Utilisé", "Stockage total", "RAM utilisée", "Temps de fonctionnement",
      "Oui", "Non", "Annuler", "Fermer", "Désinstaller", "Suppression forcée", "Ouvrir le dossier", "Rien trouvé", "Chargement…", "Analyse…",
      "Applications au démarrage", "Source", "Officielle ?", "Total", "sur tous les lecteurs", "Modèle", "Utilisateur", "Fichiers temporaires",
      "Windows précédent", "Fichier d'hibernation", "Tout est propre 👌", "Libérer la RAM", "Total des applications", "Total des pilotes", "Exécuter", "Activer",
      "— applications lancées avec Windows (les désactiver accélère le démarrage)",
      "Activé, il permet aussi de supprimer les runtimes (Visual C++, .NET), les outils du fabricant et les applications système. Le dossier Windows et les pilotes restent toujours protégés.",
      "Supprimer le mauvais élément en mode expert peut casser d'autres logiciels ou fonctions. Désactivez-le une fois terminé.",
      "Les fichiers vont dans la Corbeille — vous pouvez les restaurer. L'espace est libéré quand elle est vidée.",
      "Suppression directe, sans passer par la Corbeille. Espace libéré immédiatement.",
      "Analysez d'abord un lecteur", "Ce dossier est vide", "Sélectionnez d'abord quelque chose", "Essentiel", "Inconnu", "Vérification", "Non enregistrée",
    ],
    pt: [
      "Visão geral", "Armazenamento", "Sistema", "Painel", "Explorador de armazenamento", "Limpeza", "Pastas restantes", "Apps instalados",
      "Inicialização e velocidade", "Drivers", "Configurações", "Sobre", "Pronto",
      "O armazenamento e a saúde do seu PC num relance", "Pasta por pasta, arquivo por arquivo — veja o que ocupa espaço",
      "Apps visíveis, ocultos e não registrados — tudo num só lugar", "Pastas deixadas por apps antigos que desperdiçam espaço",
      "Limpe cache, arquivos temporários, de atualização e lixo", "Ferramentas para acelerar seu PC",
      "Drivers de hardware — oficiais ou não (bloqueados, só visualização)", "Modo especialista, idioma e informações", "StorageSense X — grátis e de código aberto",
      "Unidades", "Clique numa unidade para analisá-la", "Ganhos rápidos", "espaço que pode liberar rápido", "Calculando…", "O que esta ferramenta faz",
      "Atualizar", "Analisar", "Parar", "Subir", "Abrir no Explorador", "Explorador (pasta → arquivo)", "Maiores arquivos", "Tipos de arquivo",
      "Nome", "Tamanho", "Modificado", "Pesquisar apps ou editores…", "Tamanho (maior primeiro)", "Data de instalação (mais recente)",
      "Todos", "Oficial", "Não oficial", "Suspeito", "Oculto nas Configurações", "Pesquisar pastas…", "Ferramentas de velocidade",
      "Pesquisar dispositivos ou fornecedores…", "Modo especialista", "Idioma", "Escolha o idioma do app. Fica salvo para a próxima vez.", "App", "Fechar app",
      "Três formas de excluir", "Lixeira", "Permanente", "Exclusão forçada", "Site", "Código-fonte", "Baixar a versão mais recente",
      "Relatar um problema", "Feito por", "Bom saber", "Empreendedor e desenvolvedor · cria ferramentas gratuitas para o dia a dia",
      "Um gerenciador de armazenamento e apps gratuito e de código aberto para Windows 10 e 11. Veja o que enche seu disco, encontre apps ocultos e restos, e limpe com segurança.",
      "Funciona em qualquer PC ou notebook com Windows 10 / 11 (64-bit). Não precisa instalar.",
      "Tudo roda localmente no seu PC. Nada é enviado nem rastreado.",
      "Execute como administrador para acesso completo a apps, limpeza e reparos.",
      "A pasta do Windows e os drivers estão sempre protegidos.", "Grátis e de código aberto sob a licença MIT.",
      "Tamanhos por pasta e por arquivo, maiores arquivos e tipos de arquivo.",
      "Apps visíveis e ocultos, verificação oficial / não oficial e remoção forçada.",
      "Pastas antigas que ficaram após desinstalar e ainda ocupam espaço.",
      "Temporários, caches, arquivos de atualização, cache do navegador, despejos, Windows.old.",
      "Apps de inicialização on/off, plano de energia, RAM, DNS, otimizar unidade, reparo SFC.",
      "Só visualização (verificação WHQL / oficial) — drivers nunca são excluídos.",
      "Limpar selecionados", "Analisar novamente", "Pode ser limpo", "Selecionado", "Livre", "Usado", "Armazenamento total", "Uso de RAM", "Tempo ligado",
      "Sim", "Não", "Cancelar", "Fechar", "Desinstalar", "Remoção forçada", "Abrir pasta", "Nada encontrado", "Carregando…", "Analisando…",
      "Apps de inicialização", "Origem", "Oficial?", "Total", "em todas as unidades", "Modelo", "Usuário", "Arquivos temporários",
      "Windows anterior", "Arquivo de hibernação", "Tudo limpo 👌", "Liberar RAM", "Total de apps", "Total de drivers", "Executar", "Ativar",
      "— apps que iniciam com o Windows (desativá-los acelera a inicialização)",
      "Ativado, também permite remover runtimes (Visual C++, .NET), ferramentas do fabricante e apps do sistema. A pasta do Windows e os drivers continuam sempre protegidos.",
      "Remover a coisa errada no modo especialista pode quebrar outros programas ou recursos do PC. Desative ao terminar.",
      "Os arquivos vão para a Lixeira — pode restaurá-los se precisar. O espaço é liberado ao esvaziar a Lixeira.",
      "Excluído direto, sem passar pela Lixeira. Espaço liberado na hora.",
      "Analise uma unidade primeiro", "Esta pasta está vazia", "Selecione algo primeiro", "Essencial", "Desconhecido", "Verificando", "Não registrado",
    ],
  };

  // Long rich-text blocks (with bold parts) are swapped as a whole, keyed by data-tx.
  const HTML = {
    hi: {
      bLeft: "ये वो फ़ोल्डर हैं जो <b>किसी इंस्टॉल ऐप से मेल नहीं खाते</b> — ज़्यादातर अनइंस्टॉल के बाद बची सेटिंग्स, कैश और फ़ाइलें। <b>High</b> = महीनों से इस्तेमाल नहीं (सुरक्षित), <b>Low</b> = हाल ही में बदला (ध्यान से — पोर्टेबल ऐप हो सकता है)। डिलीट करने से पहले नाम ज़रूर देखें।",
      bDrv: "<b>ड्राइवर लॉक हैं।</b> ये आपके हार्डवेयर (डिस्प्ले, Wi-Fi, ऑडियो, टचपैड…) को चलाते हैं, इसलिए यह टूल इन्हें कभी डिलीट नहीं करता — सिर्फ़ दिखाता है कि कौन आधिकारिक (Microsoft WHQL सर्टिफ़ाइड) है और कौन नहीं।",
      dForce: "हर हाल में: चल रहे प्रोग्राम बंद, ओनरशिप (takeown) + पूरी अनुमति (icacls), रीड-ओनली हटाकर डिलीट। Windows द्वारा लॉक फ़ाइलें <b>रीस्टार्ट के बाद</b> डिलीट होती हैं।",
    },
    ur: {
      bLeft: "یہ وہ فولڈر ہیں جو <b>کسی انسٹال شدہ ایپ سے میل نہیں کھاتے</b> — زیادہ تر ان انسٹال کے بعد بچی ترتیبات، کیش اور فائلیں۔ <b>High</b> = مہینوں سے استعمال نہیں (محفوظ)، <b>Low</b> = حال ہی میں بدلا (احتیاط — پورٹیبل ایپ ہو سکتی ہے)۔ ڈیلیٹ سے پہلے نام ضرور دیکھیں۔",
      bDrv: "<b>ڈرائیورز مقفل ہیں۔</b> یہ آپ کا ہارڈویئر (ڈسپلے، Wi-Fi، آڈیو، ٹچ پیڈ…) چلاتے ہیں، اس لیے یہ ٹول انہیں کبھی ڈیلیٹ نہیں کرتا — صرف دکھاتا ہے کہ کون آفیشل (Microsoft WHQL) ہے اور کون نہیں۔",
      dForce: "ہر حال میں: چلتے پروگرام بند، ملکیت (takeown) + مکمل اجازت (icacls)، ریڈ اونلی ہٹا کر ڈیلیٹ۔ Windows کی مقفل فائلیں <b>ری اسٹارٹ کے بعد</b> ڈیلیٹ ہوتی ہیں۔",
    },
    ar: {
      bLeft: "هذه مجلدات <b>لا تطابق أي تطبيق مثبّت</b> — غالبًا إعدادات وذاكرة مؤقتة وملفات بقيت بعد إلغاء التثبيت. <b>High</b> = لم يُستخدم منذ أشهر (آمن)، <b>Low</b> = تغيّر مؤخرًا (بحذر — قد يكون تطبيقًا محمولًا). تحقق دائمًا من الاسم قبل الحذف.",
      bDrv: "<b>التعريفات مقفلة.</b> فهي تشغّل عتادك (الشاشة، Wi-Fi، الصوت، لوحة اللمس…)، لذلك لا تحذفها هذه الأداة أبدًا — بل تعرض فقط أيّها رسمي (معتمد من Microsoft WHQL) وأيّها لا.",
      dForce: "مهما كان: تُغلق البرامج العاملة، وتُؤخذ الملكية (takeown) والصلاحية الكاملة (icacls)، ثم يتم الحذف. الملفات المقفلة تُحذف <b>بعد إعادة التشغيل</b>.",
    },
    ru: {
      bLeft: "Эти папки <b>не относятся ни к одной установленной программе</b> — в основном настройки, кэш и файлы, оставшиеся после удаления. <b>High</b> = не менялись месяцами (безопасно), <b>Low</b> = менялись недавно (осторожно — это может быть портативная программа). Проверяйте имя перед удалением.",
      bDrv: "<b>Драйверы заблокированы.</b> Они управляют оборудованием (экран, Wi-Fi, звук, тачпад…), поэтому программа никогда их не удаляет — только показывает, какие официальные (сертификат Microsoft WHQL), а какие нет.",
      dForce: "Любой ценой: закрывает запущенные программы, получает владение (takeown) и полные права (icacls), снимает «только чтение» и удаляет. Заблокированные файлы удаляются <b>после перезагрузки</b>.",
    },
    es: {
      bLeft: "Estas carpetas <b>no coinciden con ninguna app instalada</b> — sobre todo ajustes, caché y archivos que quedaron al desinstalar. <b>High</b> = sin uso desde hace meses (seguro), <b>Low</b> = modificada hace poco (cuidado — puede ser una app portátil). Revisa siempre el nombre antes de eliminar.",
      bDrv: "<b>Los controladores están bloqueados.</b> Hacen funcionar tu hardware (pantalla, Wi-Fi, audio, touchpad…), así que esta herramienta nunca los elimina — solo muestra cuáles son oficiales (certificados WHQL de Microsoft) y cuáles no.",
      dForce: "Pase lo que pase: cierra los programas en ejecución, toma la propiedad (takeown) y permisos completos (icacls) y elimina. Los archivos bloqueados se eliminan <b>tras reiniciar</b>.",
    },
    fr: {
      bLeft: "Ces dossiers <b>ne correspondent à aucune application installée</b> — surtout des paramètres, caches et fichiers restés après désinstallation. <b>High</b> = inutilisé depuis des mois (sûr), <b>Low</b> = modifié récemment (prudence — peut-être une application portable). Vérifiez toujours le nom avant de supprimer.",
      bDrv: "<b>Les pilotes sont verrouillés.</b> Ils font fonctionner votre matériel (écran, Wi-Fi, audio, pavé tactile…), cet outil ne les supprime donc jamais — il indique seulement lesquels sont officiels (certifiés Microsoft WHQL).",
      dForce: "Quoi qu'il arrive : ferme les programmes en cours, prend la propriété (takeown) et les droits complets (icacls), puis supprime. Les fichiers verrouillés sont supprimés <b>après un redémarrage</b>.",
    },
    pt: {
      bLeft: "Estas pastas <b>não correspondem a nenhum app instalado</b> — principalmente configurações, cache e arquivos que ficaram após desinstalar. <b>High</b> = sem uso há meses (seguro), <b>Low</b> = alterada recentemente (cuidado — pode ser um app portátil). Confira sempre o nome antes de excluir.",
      bDrv: "<b>Os drivers estão bloqueados.</b> Eles fazem seu hardware funcionar (tela, Wi-Fi, áudio, touchpad…), por isso esta ferramenta nunca os exclui — só mostra quais são oficiais (certificados Microsoft WHQL).",
      dForce: "Aconteça o que acontecer: fecha programas em execução, assume a propriedade (takeown) e permissão total (icacls) e exclui. Arquivos bloqueados são excluídos <b>após reiniciar</b>.",
    },
  };

  let lang = "en", dict = null;
  const ORIG = new WeakMap();      // text node -> original English text
  const ORIG_ATTR = new WeakMap(); // element -> {attr: English}
  const ORIG_HTML = new WeakMap(); // element with data-tx -> English innerHTML
  let busy = false;

  function build(l) {
    const arr = T[l];
    if (!arr) return null;
    const d = new Map();
    K.forEach((k, i) => { if (arr[i]) d.set(k, arr[i]); });
    return d;
  }
  function tr(s) { return (dict && dict.get(s)) || s; }

  const LAST = new WeakMap();      // text node -> value we last wrote
  function doText(node) {
    const cur = node.nodeValue;
    if (!ORIG.has(node) || LAST.get(node) !== cur) ORIG.set(node, cur);
    const en = ORIG.get(node), key = en.trim(); if (!key) return;
    const val = dict ? en.replace(key, tr(key)) : en;
    LAST.set(node, val);
    if (cur !== val) node.nodeValue = val;
  }
  function doAttrs(el) {
    let o = ORIG_ATTR.get(el); if (!o) { o = { _last: {} }; ORIG_ATTR.set(el, o); }
    for (const a of ["placeholder", "title"]) {
      if (!el.hasAttribute(a)) continue;
      const cur = el.getAttribute(a);
      if (o[a] === undefined || o._last[a] !== cur) o[a] = cur;
      const v = dict ? tr(o[a]) : o[a];
      o._last[a] = v;
      if (cur !== v) el.setAttribute(a, v);
    }
  }
  function doHtml(el) {
    if (!ORIG_HTML.has(el)) ORIG_HTML.set(el, el.innerHTML);
    const h = (HTML[lang] || {})[el.dataset.tx];
    el.innerHTML = h || ORIG_HTML.get(el);
  }
  function walk(root) {
    if (root.nodeType === 3) { if (!root.parentElement?.closest("[data-tx],script,style,.log,.mono")) doText(root); return; }
    if (root.nodeType !== 1) return;
    if (root.matches?.("script,style")) return;
    if (root.matches?.("[data-tx]")) { doHtml(root); return; }
    if (root.matches?.("[placeholder],[title]")) doAttrs(root);
    const tw = document.createTreeWalker(root, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT, {
      acceptNode(n) {
        if (n.nodeType === 1) return n.matches("script,style,.log,.mono") ? NodeFilter.FILTER_REJECT : n.matches("[data-tx]") ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT;
        return NodeFilter.FILTER_ACCEPT;
      }
    });
    let n; while ((n = tw.nextNode())) { if (n.nodeType === 3) doText(n); else if (n.hasAttribute("placeholder") || n.hasAttribute("title")) doAttrs(n); }
    root.querySelectorAll?.("[data-tx]").forEach(doHtml);
  }
  function apply() {
    busy = true;
    try { walk(document.body); document.title = "StorageSense X"; }
    finally { busy = false; }
  }
  const mo = new MutationObserver(muts => {
    if (busy || !dict) return;
    busy = true;
    try {
      for (const m of muts) {
        if (m.type === "characterData") doText(m.target);
        else if (m.type === "attributes") doAttrs(m.target);
        else m.addedNodes.forEach(walk);
      }
    } finally { busy = false; }
  });

  function setLang(l, save) {
    if (!LANGS.some(x => x[0] === l)) l = "en";
    lang = l; dict = l === "en" ? null : build(l);
    document.documentElement.lang = l;
    document.documentElement.dir = RTL[l] ? "rtl" : "ltr";
    ["#lang", "#lang2"].forEach(s => { const e = document.querySelector(s); if (e) e.value = l; });
    apply();
    if (save && window.SSX_API) window.SSX_API("/api/settings", { language: l }).catch(() => { });
  }

  function init() {
    ["#lang", "#lang2"].forEach(s => {
      const sel = document.querySelector(s); if (!sel) return;
      sel.innerHTML = LANGS.map(([c, n]) => `<option value="${c}">${n}</option>`).join("");
      sel.onchange = () => setLang(sel.value, true);
    });
    mo.observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ["placeholder", "title"] });
  }

  window.I18N = { setLang, t: tr, get lang() { return lang; }, langs: LANGS };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init); else init();
})();
