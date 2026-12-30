<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('webhooks', function (Blueprint $table) {
            $table->id();
            $table->foreignId('user_id')->constrained()->cascadeOnDelete();
            $table->string('url');
            $table->text('secret');
            $table->json('events');
            $table->json('headers')->nullable();
            $table->boolean('active')->default(true);
            $table->timestamp('last_delivered_at')->nullable();
            $table->timestamps();
        });
    }
};
