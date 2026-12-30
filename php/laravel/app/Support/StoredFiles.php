<?php

declare(strict_types=1);

namespace App\Support;

use Closure;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Storage;
use Throwable;

/**
 * A database can take back what it did, and a disk cannot. So new files go first and are deleted again when the rest
 * fails, and old ones go last.
 */
final class StoredFiles
{
    /**
     * Write what the new files are for, or delete them.
     *
     * @template T
     *
     * @param  array<array-key, string>  $paths
     * @param  Closure(): T  $write
     * @return T
     */
    public static function orUndo(string $disk, array $paths, Closure $write): mixed
    {
        try {
            return DB::transaction($write);
        } catch (Throwable $e) {
            Storage::disk($disk)->delete($paths);

            throw $e;
        }
    }

    /**
     * Delete a file once the transaction holds. There may be none.
     */
    public static function deleteAfter(string $disk, ?string $path): void
    {
        if ($path !== null) {
            DB::afterCommit(fn () => Storage::disk($disk)->delete($path));
        }
    }
}
