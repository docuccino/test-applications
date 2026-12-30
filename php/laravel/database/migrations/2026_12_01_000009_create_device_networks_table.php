<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('device_networks', function (Blueprint $table) {
            $table->foreignUuid('device_id')->primary()->constrained()->cascadeOnDelete();
            $table->string('address', 45);
            $table->json('name_servers');
            $table->unsignedSmallInteger('vlan')->nullable();
            $table->timestamps();
        });
    }
};
