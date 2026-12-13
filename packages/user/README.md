# 🟢 🛒 User App

1. Docker Desktop खोलें और उसका **Running** status आने दें।
2. `Ecommerce/packages/user/` खोलें। Windows पर **start.cmd**, Mac पर **start.command** डबल-क्लिक करें। Linux पर इसी फ़ोल्डर में Terminal खोलकर `sh start.command` चलाएँ।
3. Build पूरा होते ही [अपनी स्क्रीन](http://localhost:3000) खुलेगी। Local demo login **buyer.local@example.com** · password **`LocalDemo#2026!`**।

**पहली जाँच** · Seller का published product खोजें और उसका detail page खोलें।

| अपने-आप क्या चलता है | इस पैकेज में |
| --- | --- |
| स्क्रीन | User App · port 3000 |
| Backend | Search, cart, wishlist, recommendations, orders और payments और उनकी ज़रूरी services |
| सेव किया डेटा | Catalog और cart MongoDB में, orders और payments MySQL में। |

Docker Desktop → **Volumes** में project के volumes देखें। [पैकेज बदलें या बंद करें](../README.md)
