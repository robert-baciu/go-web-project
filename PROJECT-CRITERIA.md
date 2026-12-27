# Cerințe proiect

## Managementul utilizatorilor, autentificare și controlul accesului (RBAC)

### Tipuri de utilizatori (roluri multiplu nivel)

- [x] **Guest:** Poate accesa pagina de prezentare (landing page), formularele
de autentificare/înregistrare și resursele publice de tip read-only.
- [x] **Member:** Deține un cont activ, își poate gestiona profilul propriu
și poate crea/edita/șterge conținutul creat de el însuși.
- [ ] **Administrator:** Control deplin asupra aplicației
(drepturi complete CRUD pe orice resursă), gestionarea utilizatorilor
și a drepturilor/rolurilor acestora.

### Autentificare și securitate

- [x] Sistem de autentificare bazat pe token-uri JWT (sau sesiuni criptate).
- [x] Salvarea securizată a parolelor prin hashing (ex. `bcrypt` / `argon2`).
- [ ] Middleware în Go pentru:
  - [x] verificare token;
  - [ ] extragere roluri din context;
  - [ ] autorizare RBAC pe rute.

### Management profil utilizator

- [ ] Creare, vizualizare și editare profil
(nume, email, descriere, imagine de profil).
- [ ] Opțiune de vizibilitate profil (`Public` / `Privat`), cu restricționarea
afișării detaliilor în funcție de vizibilitate și relațiile dintre
utilizatori (urmărire / cereri de alăturare).

## Căutare, filtrare, sortare și paginare

### Sortare și filtrare dinamică

- [ ] Posibilitatea de sortare a resurselor după diverse criterii
(data creării/modificării, alfabetic, cele mai populare/votate,
preț crescător/descrescător, rating).

### Paginare (pagination)

- [ ] Rezultatele listelor și căutărilor cu volum mare de date trebuie afișate
paginat (Offset/Limit sau Cursor-based pagination).

## Prezentare, interfață și date de test (seeding)

### Pagina de prezentare (landing page)

- [ ] Pagina principală trebuie să conțină elemente utile de prezentare
(cele mai recente sau populare elemente, categorii principale).

### Validarea datelor (form & payload validation)

- [x] Validarea strictă a tuturor câmpurilor obligatorii și a tipurilor de date
la nivel de:
  - [ ] frontend;
  - [x] backend.
- [x] Reguli de validare diferite pentru fiecare tip de date
(ex: data de finalizare a unui task trebuie să fie ulterioară datei de început).

### Set de date coerent

- [ ] Baza de date trebuie populată cu date fictive, dar coerente și realiste.

## Arhitectură tehnică backend

### Arhitectură modulară și stratificată

- [x] **HTTP Handlers / Controllers:** Gestionarea și definirea endpoint-urilor.
- [x] **Services:** Definirea logicii de business.
- [x] **Repositories:** Interacțiunea cu baza de date.

### Framework

- [x] Utilizarea framework-ului Gin.

### Bază de date, orm și migrații

- [x] Bază de date relațională (SQLite).
- [x] ORM / Query Builder (GORM).
- [x] Scripturi de migrație a bazei de date (`goose`).

### gestionarea erorilor și răspunsuri HTTP standardizate

- [x] Răspunsuri JSON consistente cu coduri de stare HTTP adecvate (
`200 OK`, `201 Created`, `400 Bad Request`, `401 Unauthorized`, `403 Forbidden`,
`404 Not Found`, `500 Internal Server Error`).
