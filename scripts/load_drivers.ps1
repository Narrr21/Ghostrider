param(
    [string]$BaseUrl = "http://localhost:8080",
    [int]$DriverCount = 200
)

if ($DriverCount -lt 1) {
    throw "DriverCount must be at least 1"
}

$created = 0
for ($i = 1; $i -le $DriverCount; $i++) {
    $body = @{
        name = "Load Driver $i"
        role = "driver"
    } | ConvertTo-Json

    try {
        $user = Invoke-RestMethod -Method Post -Uri "$BaseUrl/users" `
            -ContentType "application/json" -Body $body

        $statusBody = @{ status = "online" } | ConvertTo-Json
        Invoke-RestMethod -Method Put -Uri "$BaseUrl/drivers/$($user.id)/status" `
            -ContentType "application/json" -Headers @{ "X-User-ID" = $user.id } `
            -Body $statusBody | Out-Null

        $lat = -6.20 + (($i % 20) * 0.01)
        $lng = 106.80 + (([math]::Floor(($i - 1) / 20)) * 0.01)
        $locationBody = @{ latitude = $lat; longitude = $lng } | ConvertTo-Json
        Invoke-RestMethod -Method Put -Uri "$BaseUrl/drivers/$($user.id)/location" `
            -ContentType "application/json" -Headers @{ "X-User-ID" = $user.id } `
            -Body $locationBody | Out-Null

        $created++
    }
    catch {
        Write-Warning "Driver $i failed: $($_.Exception.Message)"
    }
}

Write-Host "Created and online: $created/$DriverCount drivers"
