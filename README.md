

#  Countries Dashboard Service
# Assignment 2

## Project info
* This Project is a web application that allows users to create, read, update, and delete dashboard configurations.
* It retrieves populated dashboards from external APIs
  (REST Countries, Open-Meteo, Currency API) and supports registering, deleting, and viewing
  webhooks for events. The webhooks are triggered automatically when a dashboard is created,
  updated, or deleted.
* The service is deployed using Docker and OpenStack, and persists data using Firestore.

## Gitlab


```

git remote add origin https://git.gvk.idi.ntnu.no/course/prog2005/prog2005-2025-workspace/katerinr/assignment-2.git
```

## Team members
- Katerina Radchenko
- Katharina Kivle
- Sofiya Yasim Ibrahim Ali

## Test and Deploy
To test the application, run the following command:

```bash
go run main.go

```



## Features

-  Register, update, delete, and view dashboard configurations
-  Retrieve populated dashboards with external data
-  Webhook registration for:
    - `REGISTER` (new dashboard)
    - `CHANGE` (dashboard update)
    - `DELETE` (dashboard removal)
    - `INVOKE` (dashboard viewed)

---

## Technologies

- Language: Go (Golang)
- Database: Firestore (Firebase)
- Hosting: Docker + OpenStack (SkyHigh)
- External APIs:
    *(Write external API's here)
---

## Error handling
`200 - OK`
`204 - No Content` After deleting the dashboard
`404 - Not Found`
`405 - Method Not Allowed`
`500 - Internal Server Error`
---

## Contributions

| Member    | Responsibilities                                                                                         |
|-----------|----------------------------------------------------------------------------------------------------------|
| Sofiya    | notifications_handler and corresponding structs, and connecting trigger webhooks to registration_handler |
| Katerina  | dashboards_handler and corresponding structs, integration with external APIs and registration_handler    |
| Katharina | status_handler and corresponding structs and registration_handler as well as testing.                    |

---

##  Deployment

This project is dockerized and deployed on **OpenStack (SkyHigh)**. The container includes:

- Go runtime
- Firebase SDK
- Exposed on port 8080

---

##  Details

- All time formats are in `"YYYYMMDD HH:mm"` format
- External APIs should be stubbed during tests
- Country/ISO code must be provided for valid webhook matching
- Each webhook registration is persistent and survives service restarts


