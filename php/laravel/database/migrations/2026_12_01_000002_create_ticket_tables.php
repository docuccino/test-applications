<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('customers', function (Blueprint $table) {
            $table->uuid('id')->primary();
            $table->string('name');
            $table->string('email')->unique();
            $table->string('phone')->nullable();
            $table->string('website')->nullable();
            $table->string('plan')->default('standard')->index();
            $table->decimal('credit_limit', 10, 2)->default(0);
            $table->date('customer_since')->nullable();
            $table->string('address_line1');
            $table->string('address_line2')->nullable();
            $table->string('address_postal_code');
            $table->string('address_city');
            $table->string('address_country', 2);
            $table->text('internal_notes')->nullable();
            $table->timestamps();
            $table->softDeletes();
        });

        Schema::create('tickets', function (Blueprint $table) {
            $table->id();
            // It is made from the id, so for a moment there is none.
            $table->string('reference')->nullable()->unique();
            // Of the mail that it came with, so that the same mail makes one ticket.
            $table->string('message_id')->nullable()->unique();
            $table->foreignUuid('customer_id')->constrained();
            $table->foreignId('team_id')->nullable()->constrained()->nullOnDelete();
            $table->foreignId('assignee_id')->nullable()->constrained('users')->nullOnDelete();
            $table->string('subject');
            $table->text('body');
            $table->string('channel');
            $table->string('status')->default('open')->index();
            $table->text('status_reason')->nullable();
            $table->unsignedTinyInteger('priority')->default(2);
            $table->json('contact')->nullable();
            $table->date('due_on')->nullable();
            $table->timestamp('resolved_at')->nullable();
            $table->timestamps();
            $table->softDeletes();
        });

        Schema::create('comments', function (Blueprint $table) {
            $table->id();
            $table->foreignId('ticket_id')->constrained()->cascadeOnDelete();
            $table->foreignId('user_id')->constrained();
            $table->text('body');
            $table->boolean('internal')->default(false);
            $table->timestamps();
        });

        Schema::create('ratings', function (Blueprint $table) {
            $table->id();
            $table->foreignId('ticket_id')->unique()->constrained()->cascadeOnDelete();
            $table->unsignedTinyInteger('score');
            $table->text('remark')->nullable();
            $table->timestamps();
        });

        Schema::create('tags', function (Blueprint $table) {
            $table->id();
            $table->string('name')->unique();
            $table->string('color')->default('#1e90ff');
            $table->timestamps();
        });

        Schema::create('taggables', function (Blueprint $table) {
            $table->foreignId('tag_id')->constrained()->cascadeOnDelete();
            $table->morphs('taggable');
            $table->primary(['tag_id', 'taggable_id', 'taggable_type']);
        });

        Schema::create('attachments', function (Blueprint $table) {
            $table->uuid('id')->primary();
            $table->morphs('attachable');
            $table->string('name');
            $table->string('path');
            $table->string('content_type');
            $table->unsignedBigInteger('size');
            $table->timestamps();
        });
    }
};
