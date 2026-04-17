# Fincons coding challenge

The objective of this challenge is to provide corrections and improvements to a small program that executes a "HealthCheck" from a file containing a list of web services.

```bash
go run main.go services.txt
# Opening services.txt
# Url: https://stackoverflow.com; Status: 200; Latency: 130ms
# Url: https://www.google.com; Status: 200; Latency: 149ms
# Url: https://go.dev; Status: 200; Latency: 149ms
# Url: https://www.docker.com; Status: 200; Latency: 149ms
# Url: https://kubernetes.io; Status: 200; Latency: 168ms
# Url: https://www.finconsgroup.com; Status: 200; Latency: 168ms
```

### HealthCheck
The `HealthCheck` function takes a list of URLs as input and returns an array of results (status code, latency, etc.).
The requests executed against the various services listed in the `services.txt` file are performed asynchronously.
The current implementation of the `HealthCheck` function contains several errors and the returned results do not meet expectations.

### Objectives
#### 1. Identify and fix the errors in the `HealthCheck` function
For each identified error, clearly describe why it produces an incorrect result and propose a solution.
Feel free to use comments to detail all the steps of your reasoning.

#### 2. Propose a better solution
If we had to run this program from a file containing millions of URLs, the current program architecture doesn't seem realistic.
Implement a simple, scalable, and idiomatic solution and don't forget to document why your solution is better than the current architecture.

### Deliverable
Submit as a PR with the label `ready for review`
