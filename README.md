# PokeApi_v2 - Infraestructura Segura en Red

Arquitectura de red segmentada con Docker Compose, `nftables`, TLS mutuo/interno con CA propia, acceso SSH mediante bastión (`jump`) y microservicios en Go (`pokeapi-broker`, `pokeapi-auth`, `pokeapi-data`).

## 1. Arquitectura y Segmentación

* **Redes:**
  * `uplink`: Conexión externa hacia el `router` (puertos mapeados `8443->443` y `2222->22`).
  * `dmz` (`10.0.1.0/24`): Aloja el bastión `jump` (`10.0.1.3`) y el proxy inverso `pokeapi-broker` (`10.0.1.4`).
  * `internal-srv` (`10.0.2.0/24`): Aloja los microservicios internos `pokeapi-auth` (`10.0.2.3`) y `pokeapi-data` (`10.0.2.4`).
  * `internal-dev` (`10.0.3.0/24`): Aloja la máquina de trabajo/administración `work` (`10.0.3.3`).
* **Cortafuegos (`nftables`):** Política por defecto `drop` en `input` y `forward` en todos los nodos, permitiendo únicamente el tráfico estrictamente necesario (HTTPS `443` hacia `broker` y desde `broker` hacia `auth`/`data`; SSH `22` vía `jump` hacia `work` y desde `work` hacia los nodos internos).

---

## 2. Requisitos Previos y Certificados

Antes de levantar la infraestructura por primera vez, asegúrate de tener generados los certificados TLS en `secrets/` (`ca.crt`, `fullchain.pem`, `privkey.pem`):

```bash
cd secrets
chmod +x gen_certs.sh
./gen_certs.sh
cd ..
