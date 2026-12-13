# 🟠 🏪 Seller Dashboard

1. Docker Desktop खोलें और उसका **Running** status आने दें।
2. `Ecommerce/packages/seller/` खोलें। Windows पर **start.cmd**, Mac पर **start.command** डबल-क्लिक करें। Linux पर इसी फ़ोल्डर में Terminal खोलकर `sh start.command` चलाएँ।
3. Build पूरा होते ही [अपनी स्क्रीन](http://localhost:3001) खुलेगी। Local demo login **seller.local@example.com** · password **`LocalDemo#2026!`**।

**पहली जाँच** · Products खोलें और अपना पहला product publish करें।

| अपने-आप क्या चलता है | इस पैकेज में |
| --- | --- |
| स्क्रीन | Seller Dashboard · port 3001 |
| Backend | Product, CMS, search और orders और उनकी ज़रूरी services |
| सेव किया डेटा | Products MongoDB में, team और coupons MySQL में, search index Typesense में। |

Docker Desktop → **Volumes** में project के volumes देखें। [पैकेज बदलें या बंद करें](../README.md)

**मौजूदा सीमाएँ** · Team स्क्रीन के staff list, invite, resend, role और disable के backend endpoints अभी बाकी हैं। Orders में status filter और अगला पेज उपलब्ध हैं। Order ID और तारीख से सभी orders की खोज का backend अभी बाकी है। Order detail खोलने के लिए Orders की सूची से order चुनें।
