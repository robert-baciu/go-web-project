# Bitswap

Bitswap este o aplicație web de tip marketplace în care utilizatorii pot cumpăra
și vinde componente de robotică noi sau second-hand, cum ar fi plăci de dezvoltare,
senzori, motoare, baterii și altele.

Ideea a pornit de la faptul că, după un proiect sau un concurs de robotică, multe
componente rămân nefolosite, iar pe site-urile obișnuite de anunțuri,
aceste piese sunt mai greu de găsit.

## Funcționalități

- **Roluri:** Vizitatorul poate vedea și căuta anunțuri, membrul poate posta și
gestiona anunțurile proprii, iar administratorul poate modera anunțurile,
categoriile și utilizatorii.
- **Anunțuri:** Titlu, descriere, preț, categorie, stare (nou, folosit, pentru piese),
imagini, specificații tehnice (tensiune, interfață) și compatibilitate (Arduino,
Raspberry Pi, ESP32).
- **Categorii:** Microcontrolere, senzori, motoare și servomotoare, drivere,
alimentare și baterii, module de comunicație, kituri.
- **Profile:** Fiecare utilizator are un profil public sau privat. Ceilalți îl pot
urmări, iar pentru un profil privat, datele de contact și alte informații adiționale
sunt vizibile doar după ce cererea de urmărire este acceptată.
- **Recenzii:** Cumpărătorii pot lăsa vânzătorului o notă de la 1 la 5 stele, iar
media apare pe profilul acestuia.
- **Căutare, filtrare și sortare:** Filtrare după categorie, stare, preț și
compatibilitate. Sortare după dată, preț, popularitate și rating.
Rezultatele sunt afișate paginat.
- **Pagina principală:** cele mai noi anunțuri, cele mai populare anunțuri și
categoriile principale.

## Endpoint-uri

Vezi  [aici](ENDPOINTS.md).

## Cerințe proiect

Vezi  [aici](PROJECT-CRITERIA.md).
