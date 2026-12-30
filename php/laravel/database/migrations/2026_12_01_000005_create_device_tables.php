<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('makers', function (Blueprint $table) {
            $table->id();
            $table->string('name');
            $table->string('sort_name')->index();
            $table->string('country', 2);
            $table->string('website')->nullable();
            $table->date('founded_on')->nullable();
            $table->date('closed_on')->nullable();
            $table->timestamps();
        });

        Schema::create('storerooms', function (Blueprint $table) {
            $table->ulid('id')->primary();
            $table->string('name');
            $table->smallInteger('floor')->default(0);
            $table->decimal('climate_humidity', 4, 1);
            $table->decimal('climate_temperature', 4, 1);
            $table->string('sensor_address')->nullable();
            $table->binary('calibration')->nullable();
            $table->json('settings');
            $table->timestamps();
        });

        Schema::create('devices', function (Blueprint $table) {
            $table->uuid('id')->primary();
            $table->foreignId('maker_id')->constrained();
            $table->foreignUlid('storeroom_id')->nullable()->constrained()->nullOnDelete();
            $table->string('serial_number')->unique();
            $table->string('name');
            $table->string('kind')->index();
            $table->string('colors')->default('');
            $table->decimal('dimensions_width_cm', 6, 2);
            $table->decimal('dimensions_height_cm', 6, 2);
            $table->decimal('replacement_value', 10, 2)->default(0);
            $table->boolean('in_service')->default(true);
            $table->date('purchased_on')->nullable();
            $table->string('photo_path')->nullable();
            $table->string('partner')->nullable()->index();
            $table->timestamps();
        });

        Schema::create('inspections', function (Blueprint $table) {
            $table->id();
            $table->foreignUuid('device_id')->constrained()->cascadeOnDelete();
            $table->string('inspector');
            $table->unsignedTinyInteger('grade');
            $table->json('findings');
            $table->timestamp('inspected_at');
            $table->timestamps();
        });

        Schema::create('loans', function (Blueprint $table) {
            $table->id();
            $table->foreignUuid('device_id')->constrained()->cascadeOnDelete();
            $table->string('borrower');
            $table->string('courier_code')->nullable();
            $table->date('starts_on');
            $table->date('due_on');
            $table->timestamps();
        });
    }
};
