<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\Stage;
use App\Http\Resources\CourseResource;
use App\Http\Resources\DeviceResource;
use App\Models\Course;
use App\Models\User;
use App\Support\LenientQuery;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Http\Response;
use Illuminate\Support\Arr;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\DB;
use Spatie\QueryBuilder\AllowedFilter;
use Spatie\QueryBuilder\AllowedInclude;
use Spatie\QueryBuilder\AllowedSort;
use Spatie\QueryBuilder\QueryBuilder;

final class CourseController
{
    /**
     * The courses that a customer can choose from. The names in the query are those of the search page of our website, so
     * they are not the ones of the other lists.
     */
    public function index(Request $request): JsonResponse
    {
        $query = new LenientQuery($request);
        $asked = Request::create('/', parameters: [
            'fields' => $request->query('fields'),
            'filter' => Arr::only((array) $request->query('where'), ['stage', 'title']),
            'sort' => explode('|', $query->text('order_by')),
            'include' => explode('|', $query->text('with')),
        ]);

        $courses = QueryBuilder::for(Course::query()->announced(), $asked)
            ->allowedFields()
            ->allowedFilters(
                AllowedFilter::callback('stage', $this->byStage(...))->default(Stage::Open->label()),
                AllowedFilter::partial('title')->delimiter('|')->ignore('any'),
            )
            ->allowedSorts(AllowedSort::field('starts', 'starts_on'), 'id')
            ->defaultSort('id')
            ->allowedIncludes(
                AllowedInclude::relationship('topics'),
                AllowedInclude::relationship('opening', 'firstSlot'),
                AllowedInclude::sum('customers', 'bookings', 'seats'),
            )
            ->paginate(10)
            ->withPath('/training');

        return response()->json($courses->through(fn (Course $course) => new CourseResource($course)));
    }

    /**
     * A course, with its devices for staff. What we own, and what it is worth, is nobody else's business.
     */
    public function show(Request $request, string $course): JsonResponse
    {
        $user = $request->user('sanctum');
        $seesDevices = $user instanceof User && $user->suspended_at === null && $user->isStaff() && $user->mayRead('devices');
        $found = Course::query()->announced()
            ->with(['topics', 'firstSlot', ...$seesDevices ? ['devices.maker'] : []])
            ->withCount('bookings')
            ->where('slug', $course)
            ->firstOrFail();

        $tag = "{$found->slug}-{$found->updated_at->getTimestamp()}";
        $answer = response()->json(new CourseResource($found))->setEtag($tag, weak: true);
        $answer->isNotModified($request);

        return $answer;
    }

    /**
     * A page that our website puts in a frame.
     */
    public function flyer(string $course): Response
    {
        return response()
            ->view('courses.flyer', ['course' => Course::query()->announced()->where('slug', $course)->firstOrFail()])
            ->header('Content-Security-Policy', 'frame-ancestors https://www.example.com');
    }

    /**
     * Number the devices again. Only one technician can do so at a time.
     */
    public function renumber(Course $course): AnonymousResourceCollection
    {
        Cache::lock("renumber:{$course->slug}", 10)->block(0, fn () => DB::transaction(function () use ($course): void {
            foreach ($course->devices()->get() as $i => $device) {
                $course->devices()->updateExistingPivot($device->id, ['position' => ($i + 1) * 10]);
            }
        }));

        return DeviceResource::collection($course->devices()->get());
    }

    /**
     * @param  Builder<Course>  $courses
     */
    private function byStage(Builder $courses, mixed $label): void
    {
        $stage = is_string($label) ? Stage::fromLabel($label) : null;
        abort_if($stage === null, 400, __('There is no stage called :stage.', ['stage' => is_string($label) ? $label : 'that']));

        $courses->where('stage', $stage);
    }
}
