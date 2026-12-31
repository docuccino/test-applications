<?php

declare(strict_types=1);

return [

    // The key that the card machines and the mail server send. Without one they are all refused.
    'integration_key' => env('INTEGRATION_KEY'),

    // The partners that we look after devices for, as "riverside:its-key,hillside:its-key". Each has a domain of its own, such as
    // riverside.partners.example.com. Without a key a partner is refused.
    'partner_keys' => (string) env('PARTNER_KEYS', ''),
    'partner_domain' => env('PARTNER_DOMAIN', 'partners.example.com'),

    // What the payment provider signs its events with. Without one they are all refused.
    'payments_secret' => env('PAYMENTS_SECRET'),

    // Who we say we are, to the applications that get our webhooks.
    'webhook_user_agent' => env('WEBHOOK_USER_AGENT', 'Helpdesk/1.0'),

    // The key of the screens at the service desks. Without one they are all guests, and so they are
    // without an account that has `is_screen`.
    'screen_key' => env('SCREEN_KEY'),

    // Whether anybody can listen to the voice guides.
    'voice_guides' => (bool) env('VOICE_GUIDES', true),

    // The service of the network carrier that says how its lines are.
    'carrier_url' => env('CARRIER_URL', 'https://status.example.com/v1'),

    // How long the reporting service takes to answer, such as "5s". It is only pretended.
    'report_delay' => env('REPORT_DELAY', '0s'),

    // How a pass is printed: "compact" for one line, or empty.
    'pass_layout' => env('PASS_LAYOUT', ''),

];
