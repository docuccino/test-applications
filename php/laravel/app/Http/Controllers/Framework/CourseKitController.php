<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Http\Requests\SaveKitRequest;
use App\Models\Course;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

/**
 * What belongs to a course. Laravel says what a change did: what came, what went, and what has other values now.
 */
final class CourseKitController
{
    /**
     * Replace the devices of a course.
     */
    public function update(SaveKitRequest $request, Course $course): JsonResponse
    {
        return response()->json($this->alone($course, fn () => $course->devices()->sync($request->places())));
    }

    /**
     * Give a course the topics that it does not have, and take away those that it has.
     */
    public function toggleTopics(Request $request, Course $course): JsonResponse
    {
        /** @var array{topics: list<int>} $chosen */
        $chosen = $request->validate([
            'topics' => ['required', 'list', 'max:40'],
            'topics.*' => ['integer', 'exists:topics,id'],
        ]);

        return response()->json([
            'course' => $course->slug,
            'changes' => $this->alone($course, fn () => $course->topics()->toggle($chosen['topics'])),
        ]);
    }

    /**
     * A second request waits. Otherwise both would add the same things.
     *
     * @param  callable(): array<array-key, mixed>  $change
     * @return array<array-key, list<mixed>>
     */
    private function alone(Course $course, callable $change): array
    {
        $changes = DB::transaction(function () use ($course, $change): array {
            Course::query()->lockForUpdate()->findOrFail($course->id);
            // Whoever has an older copy of the course has to get a new one.
            $course->touch();

            return $change();
        });

        // Laravel leaves holes in the numbers of what went, and then JSON has an object in place of a list.
        return array_map(fn (mixed $keys) => array_values((array) $keys), $changes);
    }
}
