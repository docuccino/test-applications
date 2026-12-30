<?php

declare(strict_types=1);

namespace App\Data;

use Illuminate\Http\UploadedFile;
use Spatie\LaravelData\Attributes\Validation\File;
use Spatie\LaravelData\Attributes\Validation\Image;
use Spatie\LaravelData\Attributes\Validation\Max;
use Spatie\LaravelData\Data;

final class NewAvatar extends Data
{
    public function __construct(
        #[File, Image, Max(2048)]
        public UploadedFile $avatar,
    ) {}
}
