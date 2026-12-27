$project = "delivery-test-" + [guid]::NewGuid().ToString("N")

function Compose {
    docker compose -p $project @args
    if ($LASTEXITCODE) { throw "Compose failed: $args" }
}

function CheckReady([int]$expected) {
    for ($i = 0; $i -lt 15; $i++) {
        $response = docker compose -p $project exec -T delivery wget -S -O - http://delivery:8080/readyz 2>&1
        if ($response -match "HTTP/1\.1 $expected ") { return }
        Start-Sleep 1
    }
    throw "Expected $expected, got $response"
}

try {
    Compose up --build --wait delivery
    CheckReady 200
    Compose down
    Compose up --wait delivery
    CheckReady 200
    Compose stop delivery-db
    CheckReady 503
    Compose start delivery-db
    CheckReady 200
    Compose stop nats
    CheckReady 503
    Compose start nats
    CheckReady 200
} finally {
    Compose down -v --rmi local
}
