<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('courses', function (Blueprint $table) {
            $table->id();
            $table->string('slug')->unique();
            $table->string('title');
            $table->text('summary')->nullable();
            $table->unsignedTinyInteger('stage')->default(0)->index();
            $table->date('starts_on');
            $table->date('ends_on');
            $table->timestamps();
        });

        Schema::create('course_device', function (Blueprint $table) {
            $table->foreignId('course_id')->constrained()->cascadeOnDelete();
            $table->foreignUuid('device_id')->constrained()->cascadeOnDelete();
            $table->unsignedSmallInteger('position');
            $table->text('instructions')->nullable();
            $table->timestamps();
            $table->primary(['course_id', 'device_id']);
        });

        Schema::create('topics', function (Blueprint $table) {
            $table->id();
            $table->string('name')->unique();
            $table->timestamps();
        });

        Schema::create('topicables', function (Blueprint $table) {
            $table->foreignId('topic_id')->constrained()->cascadeOnDelete();
            // A course has a number, and a device a UUID.
            $table->string('topicable_type');
            $table->string('topicable_id');
            $table->primary(['topic_id', 'topicable_id', 'topicable_type']);
        });

        Schema::create('slots', function (Blueprint $table) {
            $table->id();
            $table->foreignId('course_id')->constrained()->cascadeOnDelete();
            $table->timestamp('starts_at')->index();
            $table->unsignedSmallInteger('capacity');
            $table->unsignedInteger('price_cents');
            $table->timestamps();
        });

        Schema::create('bookings', function (Blueprint $table) {
            $table->ulid('id')->primary();
            $table->foreignId('slot_id')->constrained();
            $table->foreignId('user_id')->nullable()->constrained()->nullOnDelete();
            $table->string('name');
            $table->string('email');
            // It is encrypted, so it is longer than a number.
            $table->text('phone')->nullable();
            $table->unsignedTinyInteger('seats');
            $table->string('status')->default('confirmed');
            $table->timestamps();
        });
    }
};
