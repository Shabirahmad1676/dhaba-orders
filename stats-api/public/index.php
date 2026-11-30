<?php
declare(strict_types=1);
header('Content-Type: application/json');

$uri = parse_url($_SERVER['REQUEST_URI'] ?? '/', PHP_URL_PATH);
$version = getenv('APP_VERSION') ?: 'dev';

if ($uri === '/health') {
    echo json_encode(['status' => 'ok', 'service' => 'stats-api', 'version' => $version]);
    exit;
}

echo json_encode([
    'service' => 'stats-api',
    'version' => $version,
    'orders_per_minute' => 4,
    'top_dish' => 'Chicken Karahi',
]);

// verified ECR selective build

// trigger stats-api ecr build

// trigger stats-api build after trivy fix

// trigger stats-api build after oidc fix

// trigger stats-api build after oidc fix

// build v1 for ecr
