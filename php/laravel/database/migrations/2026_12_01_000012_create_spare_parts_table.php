<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('spare_parts', function (Blueprint $table) {
            $table->uuid('id')->primary();
            $table->string('number', 20)->unique();
            $table->string('name');
            $table->decimal('price', 8, 2);
            $table->decimal('purchase_price', 8, 2);
            $table->string('ordered_from')->nullable();
            $table->unsignedInteger('stock')->default(0);
            $table->date('sold_until')->nullable();
            $table->string('drawing')->nullable();
            $table->timestamps();
        });
    }
};
