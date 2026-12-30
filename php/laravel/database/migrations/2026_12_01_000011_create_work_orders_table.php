<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('work_orders', function (Blueprint $table) {
            $table->uuid('id')->primary();
            $table->string('code', 12)->unique();
            $table->foreignUuid('device_id')->constrained()->cascadeOnDelete();
            $table->foreignId('technician_id')->nullable()->constrained('users')->nullOnDelete();
            $table->string('state');
            $table->string('way');
            $table->string('courier')->nullable();
            $table->date('collect_on')->nullable();
            $table->string('warranty_number', 20)->nullable();
            $table->unsignedInteger('price_limit')->nullable();
            $table->json('contact');
            $table->json('accessories');
            $table->json('parts');
            $table->json('self_test')->nullable();
            $table->timestamp('finished_at')->nullable();
            $table->timestamps();
        });
    }
};
