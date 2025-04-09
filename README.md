

#  Countries Dashboard Service
# Assignment 2


## Project info
* This Project is a web application that allows users to create, read, update, and delete dashboard configurations.
* It retrieves populated dashboards from external APIs
  (REST Countries, Open-Meteo, Currency API) and supports registering, deleting, and viewing
  webhooks for events. The webhooks are triggered automatically when a dashboard is created,
  updated, or deleted.
* The service is deployed using Docker and OpenStack, and persists data using Firestore.

## Team members
- Katerina Radchenko
- Katharina Kivle
- Sofiya Yasim Ibrahim Ali

## Gitlab


```

git remote add origin https://git.gvk.idi.ntnu.no/course/prog2005/prog2005-2025-workspace/katerinr/assignment-2.git
```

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
  - REST Countries
  - Open-Meteo
  - Currency API
---

## Error handling
`200 - OK`

`204 - No Content` After deleting the dashboard

`404 - Not Found`

`405 - Method Not Allowed`

`500 - Internal Server Error`

---

## Contributions

| Member    | Responsibilities                                                                                                             |
|-----------|------------------------------------------------------------------------------------------------------------------------------|
| Sofiya    | notifications_handler and corresponding structs, and connecting trigger webhooks to registration_handler as well as testing. |
| Katerina  | docker, dashboards_handler and corresponding structs, as well as integration with external APIs, registration_handler.       |
| Katharina | status_handler and corresponding structs and registration_handler.                                                           |

---

##  Deployment

This project is dockerized and deployed on **OpenStack (SkyHigh)**. The container includes:

- Go runtime
- Firebase SDK
- Exposed on port 8080

---

## Docker
### Running locally with docker
The first step was setting up OpenStack (and the network, subnet and router), adding new rules to security groups (allowing ingress from 8080 and 22) and finally creating an instance. After connecting to the instance and installing Docker, it was time to create the Dockerfile that will be used to set up the image. Next we build the image and run it:
```
docker build -t assignment-2 .
docker run -d -p 8080:8080 --restart always assignment-2
```
#### Testing on your machine
Use the following URL to run the service:
- http://10.212.174.10:8080

---

##  Details

- All time formats are in `"YYYYMMDD HH:mm"` format
- Country/ISO code must be provided for valid webhook matching
- Each webhook registration is persistent and survives service restarts

## Testing


A range of tests have been implemented to ensure that the core functionality of the system works as expected. These tests cover handling of webhooks, creation and retrieval of dashboards, as well as system status verification.

The focus of the tests has been to:
- Validate the use of correct HTTP methods (such as GET, POST, and DELETE).
- Ensure the system correctly handles invalid requests, such as malformed JSON or missing IDs.
- Check response codes and error handling to ensure the correct status is returned in various scenarios.

The tests are written using Go’s built-in `testing` package, along with `assert` for clear and expressive validation.

#### Example command to run the tests:
```bash
go test 
```

The tests are located in the `testing_Handler` folder and cover the following components:
- `notification_Handler`
- `registrations_Handler`
- `status_Handler`
- `dashboards_Handler`

These tests help ensure the reliability of the system by catching errors early and supporting robust, stable operation.