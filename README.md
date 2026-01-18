# PoolCar 🚗

PoolCar es una plataforma backend para la gestión de **viajes compartidos**, donde los usuarios pueden participar como **conductores** o **pasajeros**.  
El sistema está diseñado con una **arquitectura de microservicios**, comunicación síncrona y asíncrona, y aplica reglas de negocio relacionadas con saldo, bonificaciones y comisiones.

---

## 🧩 Roles del sistema

### 👨‍✈️ Conductor
- Crea un viaje.
- Se agrega automáticamente como pasajero ocupando un lugar del vehículo.
- Puede crear un viaje teniendo en cuenta las reglas de negocio.
- Recibe una **bonificación del 0.1% del valor del vehículo** utilizado en el viaje.

### 🧍 Pasajero
- Se puede unir a un viaje teniendo en cuenta las reglas de negocio.
- Recibe una **bonificación de $500** si realizó al menos un viaje en el pasado.

---

## 💰 Reglas de negocio

- Un conductor puede crear un viaje si:
  - No tiene saldo negativo.
- Un pasajero puede unirse a un viaje si:
  - No tiene saldo negativo.
  - Hay espacio disponible en el vehículo.
- El costo total del viaje se divide en **partes iguales** entre todos los pasajeros (incluido el conductor).
- A cada usuario se le aplican bonificaciones según su rol e historial.

### Carga de saldo
- Los usuarios pueden cargar saldo en su cuenta.
- La carga tiene una **comisión**, que varía según el rol y condiciones.

#### Comisión para conductores
- **1%** si el vehículo tiene menos de 5 años.
- **10%** si el vehículo tiene 5 años o más.

#### Comisión para pasajeros
- **10%** solo si **no realizó ningún viaje en los últimos 30 días**.

---

## 🏗️ Arquitectura

El proyecto está compuesto por 3 **microservicios**, cada uno con:

- **Arquitectura Hexagonal (Ports & Adapters)**
- API HTTP expuesta
- Comunicación entre servicios mediante:
  - **gRPC** (síncrona)
  - **RabbitMQ** (asíncrona)

### Comunicación entre servicios

#### gRPC (síncrona)
Usada cuando se requiere una respuesta inmediata, por ejemplo:
- Consultar el saldo de un usuario para determinar si puede crear o unirse a un viaje.

#### RabbitMQ (asíncrona)
Usada para procesos desacoplados, por ejemplo:
- Procesamiento de un viaje y descuento de saldo.

---

## 🛠️ Tecnologías y arquitecturas utilizadas

- **Golang**
- **Echo**
- **gRPC**
- **RabbitMQ**
- **PostgreSQL**
- **JWT**
- **bcrypt**
- **Docker / Docker Compose**
- **Microservicios**
- **Arquitectura Hexagonal**

---

## 🔐 Autenticación y seguridad

- Autenticación basada en **JWT**
- Contraseñas hasheadas con **bcrypt**
- Validación de reglas de negocio en operaciones críticas

---

## ⚙️ Configuración del entorno

Cada servicio cuenta con su propio archivo `.env`, el cual **no se versiona**.  
Se incluye un archivo `.env.example` con las variables necesarias para configurar cada servicio.

```env
DB_USER=
DB_PASSWORD=
DB_NAME=
DB_HOST=
DB_PORT=
SECRET=
RABBIT_ADDRESS=
RABBIT_NAME=

```

📂 Estructura del proyecto

El proyecto está compuesto por tres microservicios principales: Trip, User y Vehicle.
Todos siguen una arquitectura similar basada en Arquitectura Hexagonal.

📂 Trip Service
```text
trip-service/
├── cmd/
│   ├── application/
│   │   └── app.go
│   ├── config/
│   │   └── config.go
│   ├── handlers/
│   │   └── trip.go
│   ├── middleware/
│   │   └── middlewares.go
│   ├── rabbitmq/
│   │   └── rabbitmq.go
│   ├── router/
│   │   └── trip.go
│   └── main.go
│
├── internal/
│   ├── domain/
│   │   ├── trip.go
│   │   └── tripError.go
│   ├── ports/
│   │   └── trip.go
│   ├── repositories/
│   │   └── postgreSql/
│   │       ├── connect.go
│   │       ├── trip.go
│   │       └── migrations/
│   │           ├── 000001_create_trips_table.up.sql
│   │           └── 000001_create_trips_table.down.sql
│   └── service/
│       └── trip.go
│
├── .env
├── go.mod
└── go.sum
```

📂 User Service
```text
user-service/
├── cmd/
│   ├── application/
│   │   └── appUser.go
│   ├── config/
│   │   └── config.go
│   ├── handlers/
│   │   └── user.go
│   ├── rabbitmq/
│   │   └── rabbitmq.go
│   ├── router/
│   │   └── user.go
│   └── main.go
│
├── internal/
│   ├── domain/
│   │   ├── login.go
│   │   ├── user.go
│   │   └── userError.go
│   ├── ports/
│   │   └── user.go
│   ├── repositories/
│   │   └── postgreSql/
│   │       ├── connect.go
│   │       ├── user.go
│   │       └── migrations/
│   │           ├── 000001_create_users_table.up.sql
│   │           └── 000001_create_users_table.down.sql
│   └── service/
│       ├── user.go
│       └── user_gRPC.go
│
├── proto/
│   ├── user.proto
│   ├── user.pb.go
│   └── user_grpc.pb.go
│
├── .env
├── go.mod
└── go.sum
```

📂 Vehicle Service
```text
vehicle-service/
├── cmd/
│   ├── application/
│   │   └── appVehicle.go
│   ├── config/
│   │   └── config.go
│   ├── handlers/
│   │   └── vehicle.go
│   ├── middleware/
│   │   └── middlewares.go
│   ├── router/
│   │   └── vehicle.go
│   └── main.go
│
├── internal/
│   ├── domain/
│   │   ├── vehicle.go
│   │   └── vehicleError.go
│   ├── ports/
│   │   └── vehicle.go
│   ├── repositories/
│   │   └── postgreSql/
│   │       ├── connect.go
│       ├── vehicle.go
│       └── migrations/
│           ├── 000001_create_vehicles_table.up.sql
│           └── 000001_create_vehicles_table.down.sql
│   └── service/
│       ├── vehicle.go
│       └── vehicle_gRPC.go
│
├── proto/
│   ├── vehicle.proto
│   ├── vehicle.pb.go
│   └── vehicle_grpc.pb.go
│
├── .env
├── go.mod
└── go.sum
```
---

🚀 Ejecución del proyecto

Actualmente Docker se utiliza únicamente para levantar RabbitMQ.

```bash
docker compose up -d
```

Cada servicio se ejecuta de forma independiente desde su directorio raíz.

###Trip Service
```bash
cd trip-service
go run ./cmd
```

###User Service
```bash
cd user-service
go run ./cmd
```

###Vehicle Service
```bash
cd vehicle-service
go run ./cmd

