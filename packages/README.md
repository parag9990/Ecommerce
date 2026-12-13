# 🧰 अपना पैकेज चुनें

**पहली बार** · GitHub से `dev` का ZIP डाउनलोड करके extract करें, या अपना मौजूदा `dev` checkout अपडेट करें। Docker Desktop (Compose 2.24.4+) और Python 3.9+ चाहिए। Windows में Python का **py launcher** भी चुनें।

| पैकेज खोलें | पहला काम |
| --- | --- |
| [🟠 🏪 Seller Dashboard](./seller/) | Products खोलें और अपना पहला product publish करें। |
| [🟢 🛒 User App](./user/) | Seller का published product खोजें और उसका detail page खोलें। |
| [🟣 📊 Session Analytics](./analytics/) | पहले User App में कोई product खोलें। यहाँ Sessions में समय चुनकर वह visit देखें। |
| [🔵 🛡️ Super Admin](./admin/) | Dashboard खोलें और Users या Orders में किसी record की details देखें। |

**चलाएँ** · Docker Desktop शुरू करें → चुने हुए फ़ोल्डर की start फ़ाइल चलाएँ → browser में login करें। पहली build में समय लग सकता है।

**बदलें** · इसी checkout से दूसरे पैकेज की start फ़ाइल चलाएँ। पिछली स्क्रीन बंद होगी और सेव किया डेटा रहेगा।

**बंद करें** · `Ecommerce` फ़ोल्डर में Terminal खोलें। Windows पर `py -3 scripts/mode.py stop`, Mac/Linux पर `python3 scripts/mode.py stop` चलाएँ।

**डेटा कहाँ है?** Docker Desktop → **Volumes** खोलें। नाम के अंत में `mongodb_data` (products और visits), `mysql_data` (accounts और orders) या `typesense_data` (search index) दिखेगा। अगली बार उसी project folder से चलाएँ। Volumes हटाने पर डेटा मिटता है।
