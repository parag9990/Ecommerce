# 🔵 🛡️ Super Admin

1. Docker Desktop खोलें और उसका **Running** status आने दें।
2. `Ecommerce/packages/admin/` खोलें। Windows पर **start.cmd**, Mac पर **start.command** डबल-क्लिक करें। Linux पर इसी फ़ोल्डर में Terminal खोलकर `sh start.command` चलाएँ।
3. Build पूरा होते ही [अपनी स्क्रीन](http://localhost:3003) खुलेगी। Local demo login **superadmin.local@example.com** · password **`LocalDemo#2026!`**।

**पहली जाँच** · Dashboard खोलें और Users या Orders में किसी record की details देखें।

| अपने-आप क्या चलता है | इस पैकेज में |
| --- | --- |
| स्क्रीन | Super Admin · port 3003 |
| Backend | Superadmin, users, orders, payments और sessions और उनकी ज़रूरी services |
| सेव किया डेटा | Admin records MySQL में और session history MongoDB में। |

Docker Desktop → **Volumes** में project के volumes देखें। [पैकेज बदलें या बंद करें](../README.md)
