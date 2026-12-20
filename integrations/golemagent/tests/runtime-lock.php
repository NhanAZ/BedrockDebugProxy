<?php

declare(strict_types=1);

if ($argc !== 2 || !is_dir($argv[1])) {
	fwrite(STDERR, "Usage: php tests/runtime-lock.php RUNTIME_SOURCE_DIRECTORY\n");
	exit(2);
}

$root = rtrim($argv[1], "/\\") . DIRECTORY_SEPARATOR;
$lockPath = __DIR__ . '/../runtime-lock.json';
$manifest = json_decode(file_get_contents($lockPath), true, 32, JSON_THROW_ON_ERROR);
$checked = 0;
foreach ($manifest['sha256'] as $relativePath => $expected) {
	$path = $root . str_replace('/', DIRECTORY_SEPARATOR, $relativePath);
	if (!is_file($path)) {
		fwrite(STDERR, "Missing locked runtime file: $relativePath\n");
		exit(1);
	}
	$actual = hash_file('sha256', $path);
	if (!hash_equals($expected, $actual)) {
		fwrite(STDERR, "Runtime hash mismatch: $relativePath\n");
		exit(1);
	}
	$checked++;
}

fwrite(STDOUT, json_encode(['passed' => true, 'files_checked' => $checked], JSON_THROW_ON_ERROR) . "\n");
