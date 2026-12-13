# 🟣 📊 Session Analytics

1. Docker Desktop खोलें और उसका **Running** status आने दें।
2. `Ecommerce/packages/analytics/` खोलें। Windows पर **start.cmd**, Mac पर **start.command** डबल-क्लिक करें। Linux पर इसी फ़ोल्डर में Terminal खोलकर `sh start.command` चलाएँ।
3. Build पूरा होते ही [अपनी स्क्रीन](http://localhost:3002) खुलेगी। Local demo login **analytics.admin.local@example.com** · password **`LocalDemo#2026!`**।

**पहली जाँच** · पहले User App में कोई product खोलें। यहाँ Sessions → **All statuses** चुनें, समय सीमा तय करें और **Next** से बाकी pages देखें। Live view में केवल active sessions दिखते हैं।

| अपने-आप क्या चलता है | इस पैकेज में |
| --- | --- |
| स्क्रीन | Session Analytics · port 3002 |
| Backend | Session service, login और API gateway और उनकी ज़रूरी services |
| सेव किया डेटा | Visits और session history MongoDB में। |

Docker Desktop → **Volumes** में project के volumes देखें। [पैकेज बदलें या बंद करें](../README.md)
