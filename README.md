# eneoalerts

Go Client for calling the Eneo Alerts API

### Overview

`eneoalerts` is a Go package that provides a simple client for interacting with the Eneo Alerts API. It allows developers to programmatically retrieve electricity outage alerts and related information for different regions served by Eneo.

## Quick start

Install the package:

```sh
go get github.com/Iknite-Space/eneoalerts
```

Example usage:

```go
package main

import (
    "context"
    "fmt"

    "github.com/Iknite-Space/eneoalerts"
)

func main() {
    client := eneoalerts.DefaultClient()

    resp, err := client.GetAlerts(context.Background(), eneoalerts.GetAlertsRequest{
        RegionID: eneoalerts.RegionIDLittoral,
    })
    if err != nil {
        panic(err)
    }

    for _, alert := range resp.Data {
        fmt.Println("Alert ID:", alert)
    }
}
```
