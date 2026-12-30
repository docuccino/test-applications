<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('invoices', function (Blueprint $table) {
            $table->uuid('id')->primary();
            $table->foreignUuid('customer_id')->constrained();
            $table->string('number')->unique();
            $table->string('status')->default('draft')->index();
            $table->string('currency', 3)->default('EUR');
            $table->decimal('total', 12, 2)->default(0);
            $table->date('issued_on')->nullable();
            $table->date('due_on')->nullable();
            $table->timestamp('paid_at')->nullable();
            $table->timestamps();
        });

        Schema::create('payments', function (Blueprint $table) {
            $table->id();
            $table->foreignUuid('invoice_id')->constrained();
            $table->string('idempotency_key');
            $table->timestamp('charging_until');
            $table->json('receipt')->nullable();
            $table->timestamps();
            $table->unique(['invoice_id', 'idempotency_key']);
        });

        Schema::create('invoice_lines', function (Blueprint $table) {
            $table->id();
            $table->foreignUuid('invoice_id')->constrained()->cascadeOnDelete();
            $table->string('description');
            $table->unsignedInteger('quantity');
            $table->decimal('unit_price', 12, 2);
        });

        Schema::create('credits', function (Blueprint $table) {
            $table->id();
            $table->string('holder');
            $table->unsignedInteger('balance')->default(0);
            $table->date('expires_on');
            $table->string('partner')->nullable()->index();
            $table->string('frozen_by')->nullable();
            $table->timestamps();
        });

        Schema::create('credit_charges', function (Blueprint $table) {
            $table->id();
            $table->foreignId('credit_id')->constrained()->cascadeOnDelete();
            $table->unsignedBigInteger('amount');
            $table->string('reference')->unique();
            $table->timestamps();
        });
    }
};
