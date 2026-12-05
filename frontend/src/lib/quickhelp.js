// "Quick help" works with NO AI at all: it matches keywords (Hindi, Hinglish, English)
// and points the user to the right page. Used when no AI provider is configured.
const INTENTS = [
  { words: ['income', 'aay', 'आय', 'aamdani', 'आमदनी'], to: '/certificates/income-certificate',
    en: 'For an income certificate, apply through e-Mitra or SSO Rajasthan. Open the certificate page for documents and steps.',
    hi: 'आय प्रमाण पत्र के लिए ई-मित्र या SSO राजस्थान से आवेदन करें। दस्तावेज़ और चरण के लिए प्रमाण पत्र पेज खोलें।' },
  { words: ['caste', 'jati', 'जाति', 'sc ', 'obc'], to: '/certificates/caste-certificate',
    en: 'For a caste certificate, see the documents and steps on the certificate page.',
    hi: 'जाति प्रमाण पत्र के लिए प्रमाण पत्र पेज पर दस्तावेज़ और चरण देखें।' },
  { words: ['domicile', 'mool', 'niwas', 'मूल', 'निवास'], to: '/certificates/mool-niwas',
    en: 'For a domicile (mool niwas) certificate, open the certificate page.',
    hi: 'मूल निवास प्रमाण पत्र के लिए प्रमाण पत्र पेज खोलें।' },
  { words: ['scheme', 'yojana', 'योजना', 'scholarship', 'छात्रवृत्ति', 'kisan', 'किसान', 'pension', 'पेंशन', 'eligib', 'पात्र'], to: '/schemes',
    en: 'Answer a few questions on the scheme finder to see which schemes you may qualify for. The department makes the final decision.',
    hi: 'योजना खोज में कुछ सवालों के जवाब दें और देखें कि आप किन योजनाओं के पात्र हो सकते हैं। अंतिम निर्णय विभाग का होता है।' },
  { words: ['scam', 'fraud', 'ठगी', 'धोखा', 'otp', 'lottery', 'लॉटरी', 'kyc', 'link', 'लिंक', 'message', 'संदेश', 'sms', 'call'], to: '/cyber',
    en: 'Never share an OTP. Paste the message into CyberShield to check it. If you lost money, call 1930 immediately.',
    hi: 'कभी भी OTP साझा न करें। संदेश को साइबर शील्ड में डालकर जांचें। पैसे गए हों तो तुरंत 1930 पर कॉल करें।' },
  { words: ['website', 'वेबसाइट', 'site', 'fake', 'नकली'], to: '/cyber/website',
    en: 'Check whether a website is an official government site with the fake website checker.',
    hi: 'नकली वेबसाइट जांच से देखें कि वेबसाइट आधिकारिक सरकारी साइट है या नहीं।' },
  { words: ['qr', 'upi', 'scan', 'स्कैन', 'payment', 'भुगतान', 'refund'], to: '/verify',
    en: 'Scanning a QR code never gives you money. Check what a QR code does on the Stamp & QR page.',
    hi: 'QR कोड स्कैन करने से कभी पैसे नहीं मिलते। स्टाम्प व QR पेज पर देखें कि QR कोड क्या करता है।' },
  { words: ['notary', 'नोटरी', 'stamp', 'स्टाम्प', 'vendor', 'विक्रेता'], to: '/directory',
    en: 'Find verified notaries and stamp vendors in the directory.',
    hi: 'निर्देशिका में सत्यापित नोटरी और स्टाम्प विक्रेता खोजें।' },
  { words: ['affidavit', 'शपथ', 'declaration', 'घोषणा', 'undertaking', 'वचन', 'draft', 'मसौदा'], to: '/drafts',
    en: 'Prepare a draft in the document generator. It is not legally valid until signed on stamp paper and notarised.',
    hi: 'दस्तावेज़ जनरेटर में मसौदा तैयार करें। स्टाम्प पेपर पर हस्ताक्षर और नोटरी के बिना यह मान्य नहीं है।' },
  { words: ['track', 'status', 'स्थिति', 'application', 'आवेदन'], to: '/applications',
    en: 'Save your application number and dates in the application tracker to get reminders.',
    hi: 'अनुस्मारक के लिए आवेदन ट्रैकर में आवेदन संख्या और तारीखें सेव करें।' },
  { words: ['document', 'दस्तावेज़', 'locker', 'लॉकर', 'upload', 'अपलोड'], to: '/locker',
    en: 'Keep your documents encrypted in the secure locker on this computer.',
    hi: 'अपने दस्तावेज़ इस कंप्यूटर पर सुरक्षित लॉकर में एन्क्रिप्ट करके रखें।' },
  { words: ['misuse', 'दुरुपयोग', 'leak', 'copy', 'कॉपी', 'aadhaar', 'आधार'], to: '/doctrace',
    en: 'DocTrace looks for copies of your document in registered sources. You can also report misuse.',
    hi: 'DocTrace पंजीकृत स्रोतों में आपके दस्तावेज़ की कॉपी खोजता है। आप दुरुपयोग की शिकायत भी कर सकते हैं।' },
]

export function quickHelp(text) {
  const t = ` ${String(text).toLowerCase()} `
  const scored = INTENTS.map((i) => ({ i, n: i.words.filter((w) => t.includes(w)).length })).filter((x) => x.n > 0)
  scored.sort((a, b) => b.n - a.n)
  if (!scored.length) {
    return {
      en: 'I could not match that. Try words like "income certificate", "scheme", "scam message" or "notary".',
      hi: 'मैं समझ नहीं पाया। "आय प्रमाण पत्र", "योजना", "ठगी संदेश" या "नोटरी" जैसे शब्द आज़माएं।',
      to: null,
    }
  }
  return { en: scored[0].i.en, hi: scored[0].i.hi, to: scored[0].i.to }
}
