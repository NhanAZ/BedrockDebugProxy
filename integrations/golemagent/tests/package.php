<?php

declare(strict_types=1);

if ($argc !== 2 || !is_file($argv[1])) {
	fwrite(STDERR, "Usage: php tests/package.php ADAPTER.phar\n");
	exit(2);
}

$phar = new Phar($argv[1]);
$required = ['plugin.yml', 'LICENSE', 'runtime-lock.json', 'GOLEM-LICENSE.txt', 'src/Agent.php', 'src/Actions.php', 'src/View.php', 'src/Personality.php', 'src/Behaviour.php'];
foreach ($required as $path) {
	if (!isset($phar[$path])) {
		fwrite(STDERR, "Missing PHAR entry: $path\n");
		exit(1);
	}
}

$manifest = json_decode($phar['runtime-lock.json']->getContent(), true, 32, JSON_THROW_ON_ERROR);
if (($manifest['revision'] ?? null) !== '18c86ea25b1d67fa9ceb6079c46ade2f8f99fc31' || ($manifest['patch'] ?? null) !== 'bdp-runtime-compat-2') {
	fwrite(STDERR, "The adapter PHAR has an unexpected Golem runtime lock.\n");
	exit(1);
}

fwrite(STDOUT, json_encode(['passed' => true, 'entries_checked' => count($required)], JSON_THROW_ON_ERROR) . "\n");
