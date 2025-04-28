# GoC2C-Framework

Small overview of the project and give much credit to Faan Rossouw

## What is a C2 (Command and Control) Framework?



## How a C2 Framework Functions (Explaining to myself as I learn these concepts)

It starts with a listener. A listener is an element of the program that lits and waits for incoming connections.
In this case, a listener is listening on the attackers server on a specific port for a victim machine to call back to it.
That connection is then handed off to the Handler.

A Handler, handles what we do with this incoming connection. It processes the incoming traffic after the listener accepts it and decides how to read the requrest, and what response to send back.
- Fill with more specific detail releating to this projects implementation

The Router directs different types of traffic to different handlers, so that it can be processed correctly.


## 3rd Party Library's Used
- Chi
    I am no expert in Go's standard or 3rd party libraries but Faan Ross used the Chi library as the router for this project as it offers fine-grained control over middleware implementation. (Middleware is code that sits between the listener accepting the connection and the handler actually processing the request - Like an extra step that can handle authentication, encrypting/decrypting communication, checking or modifying something about the request or response; Things like that)