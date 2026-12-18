<p align="center"><img src="assets/demo.gif" alt="ARA 1448 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1448 logo" width="120"></p>

# ARA 1448 — Moon Crater Atlas

**Un atlas en relieve de los grandes cráteres y mares de la Luna — filtra, ordena y revisa el terminador de hoy.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1448/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1448 cataloga cráteres y mares lunares famosos con diámetro, profundidad, latitud/longitud y edad. Filtra por tamaño y hemisferio, ordena el atlas, mira estadísticas y estima qué formaciones quedan cerca del terminador para una fase lunar dada — donde las sombras del relieve son más largas.

- Mapa de relieve: formaciones dibujadas en el disco lunar por lat/lon
- Filtros por diámetro, hemisferio y tipo; estadísticas del atlas
- Estimación del terminador desde la edad de la fase en días
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico del propio código

## Interfaz

![ARA 1448](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1448 demo
./bin/ara1448 atlas exemplo/craters.json
./bin/ara1448 grafico assets/grafico.svg
./bin/ara1448 serve   # http://127.0.0.1:14480
make check
```

## Demo determinista

```text
ARA 1448 — Moon Crater Atlas (demo, 2026-12-18)
- Oceanus Procellarum    mare   diameter   2568 km  lat   18.4  lon  -57.4  ~3.9 Ga
- Mare Imbrium           mare   diameter   1145 km  lat   32.8  lon  -15.6  ~3.9 Ga
- Mare Tranquillitatis   mare   diameter    873 km  lat    8.5  lon   31.4  ~3.8 Ga
- Mare Nubium            mare   diameter    715 km  lat  -21.3  lon  -16.6  ~3.9 Ga
- Mare Serenitatis       mare   diameter    674 km  lat   27.0  lon   17.5  ~3.9 Ga
- Mare Crisium           mare   diameter    556 km  lat   17.0  lon   59.1  ~3.9 Ga
- Schickard              crater diameter    227 km  lat  -44.4  lon  -55.3  ~3.9 Ga
- Clavius                crater diameter    225 km  lat  -58.4  lon  -14.4  ~4 Ga
- Petavius               crater diameter    177 km  lat  -25.3  lon   60.4  ~3.9 Ga
- Grimaldi               crater diameter    173 km  lat   -5.2  lon  -68.6  ~3.9 Ga
- Langrenus              crater diameter    132 km  lat   -8.9  lon   61.1  ~3.2 Ga
- Plato                  crater diameter    101 km  lat   51.6  lon   -9.4  ~3.8 Ga
- Theophilus             crater diameter    100 km  lat  -11.4  lon   26.4  ~1.4 Ga
- Copernicus             crater diameter     93 km  lat    9.6  lon  -20.0  ~800 Ma
- Aristoteles            crater diameter     87 km  lat   50.2  lon   17.4  ~3.8 Ga
- Tycho                  crater diameter     86 km  lat  -43.3  lon  -11.2  ~108 Ma
- Aristarchus            crater diameter     40 km  lat   23.7  lon  -47.4  ~450 Ma
- Kepler                 crater diameter     32 km  lat    8.1  lon  -38.0  ~1 Ga
18 features (12 craters, 6 maria) · largest Oceanus Procellarum 2568 km · phase age 9 d: first quarter, 66.9% lit, terminator lon -19.7°, near: [Tycho Copernicus Clavius Plato Mare Imbrium Mare Nubium]
```

## Ejemplo de entrada

Ver [`exemplo/`](exemplo/) — datos de referencia fijos (2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1448","porta":14480}` — comprobación de salud |
| GET | `/api/demo` | datos de la demo determinista |
| POST | `/api/atlas` | comando principal (JSON entra, JSON sale) |

## Pruebas

```bash
make check
```

Las pruebas cubren el núcleo, la CLI/API y la regla trilingüe (diccionarios EN/PT/ES con las mismas claves, selector de idioma, tres README enlazados).

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:14480`, sin red externa, sin CDN y sin telemetría. Solo biblioteca estándar, cero dependencias.

## Límites honestos

Las coordenadas y tamaños son valores publicados redondeados de formaciones conocidas del lado visible; la estimación del terminador es una aproximación geométrica simple, sin efeméride precisa ni libración. Para planificar observación, contrasta con un almanaque actual.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
