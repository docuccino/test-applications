<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Enums\Role;
use App\Enums\WorkOrderState;
use App\Enums\WorkPlace;
use App\Http\Middleware\RequireActive;
use App\Http\Middleware\RequireScope;
use App\Http\Middleware\RequireStaff;
use App\Http\Middleware\RequireTechnician;
use App\Http\Requests\SelfTestRequest;
use App\Http\Requests\StoreWorkOrderRequest;
use App\Http\Resources\WorkOrderResource;
use App\Models\Device;
use App\Models\User;
use App\Models\WorkOrder;
use Closure;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;
use Illuminate\Http\Resources\Json\ResourceCollection;
use Illuminate\Http\Response;
use Illuminate\Routing\Attributes\Controllers\Middleware;
use Illuminate\Routing\Attributes\Controllers\WithoutMiddleware;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;
use Symfony\Component\HttpFoundation\StreamedJsonResponse;

/**
 * The repairs of our devices.
 */
#[Middleware('auth:sanctum')]
#[Middleware(RequireActive::class)]
#[Middleware(RequireStaff::class, only: ['index', 'show', 'search', 'export'])]
#[Middleware(RequireScope::class.':devices:read,devices:write', only: ['index', 'show', 'search', 'export'])]
#[Middleware(RequireTechnician::class, only: ['store', 'update', 'destroy', 'saveSelfTest'])]
#[Middleware(RequireScope::class.':devices:write', only: ['store', 'update', 'destroy', 'saveSelfTest'])]
#[Middleware('throttle:work-order-codes', only: ['track'])]
final class WorkOrderController
{
    /**
     * The repairs of one device, the last one first.
     */
    public function index(Device $device): ResourceCollection
    {
        return WorkOrder::query()->whereBelongsTo($device)->with('technician')->latest()->latest('id')->paginate(10)->withQueryString()->toResourceCollection();
    }

    public function store(StoreWorkOrderRequest $request, Device $device): JsonResource
    {
        /** @var array<string, mixed> $fields */
        $fields = $request->safe()->except(['warranty', 'battery_removed']);
        $order = new WorkOrder($fields);
        $order->device()->associate($device)->save();

        return $order->toResource();
    }

    public function show(WorkOrder $order): JsonResource
    {
        return $order->load('technician')->toResource();
    }

    /**
     * What there is of it, with PUT too: the rest of a repair does not change.
     */
    public function update(Request $request, WorkOrder $order): WorkOrderResource
    {
        /** @var array{technician_id?: int|null} $fields */
        $fields = $request->validate([
            'state' => ['sometimes', Rule::enum(WorkOrderState::class)->except(WorkOrderState::Waiting)],
            'technician_id' => [
                'sometimes', 'nullable', 'integer:strict',
                Rule::exists(User::class, 'id')->where('role', Role::Technician->value)->whereNull('suspended_at'),
            ],
        ]);

        return $this->change($order, function (WorkOrder $order) use ($request, $fields) {
            if (array_key_exists('technician_id', $fields)) {
                $order->technician_id = $fields['technician_id'];
            }
            $state = $request->enum('state', WorkOrderState::class);
            if ($state !== null) {
                $order->state = $state;
                $order->finished_at = $state === WorkOrderState::Finished ? now()->toImmutable() : null;
            }
        });
    }

    public function destroy(WorkOrder $order): Response
    {
        DB::transaction(function () use ($order) {
            $locked = WorkOrder::query()->lockForUpdate()->findOrFail($order->id);
            Gate::authorize('delete', $locked);
            $locked->delete();
        });

        return response()->noContent();
    }

    /**
     * What the device found out about itself, in the words of `resources/schemas/self-test.json`.
     */
    public function saveSelfTest(SelfTestRequest $request, WorkOrder $order): WorkOrderResource
    {
        return $this->change($order, function (WorkOrder $order) use ($request) {
            $order->self_test = $request->safe(['finished_at', 'passed', 'firmware', 'checks']);
        });
    }

    /**
     * A search with more in it than fits in an address. So it is a QUERY, which has a body and changes nothing.
     */
    public function search(Request $request): ResourceCollection
    {
        $request->validate([
            'states' => ['sometimes', 'list', 'max:4'],
            'states.*' => ['required', Rule::enum(WorkOrderState::class), 'distinct'],
            'way' => ['sometimes', Rule::enum(WorkPlace::class)],
            'price_from' => ['sometimes', 'integer:strict', 'min:0'],
            'price_to' => ['sometimes', 'integer:strict', 'gt:price_from'],
        ]);

        return WorkOrder::query()
            ->when($request->enums('states', WorkOrderState::class), fn ($found, array $states) => $found->whereIn('state', $states))
            ->when($request->enum('way', WorkPlace::class), fn ($found, WorkPlace $way) => $found->where('way', $way))
            ->when($request->has('price_from'), fn ($found) => $found->where('price_limit', '>=', $request->integer('price_from')))
            ->when($request->has('price_to'), fn ($found) => $found->where('price_limit', '<=', $request->integer('price_to')))
            ->oldest()->oldest('id')
            ->limit(50)
            ->get()
            ->toResourceCollection();
    }

    /**
     * All of them, as they come out of the database, so they are never in memory together.
     */
    public function export(): StreamedJsonResponse
    {
        return response()->streamJson([
            'made_at' => now(),
            'work_orders' => WorkOrder::query()->lazyById(100)->map(fn (WorkOrder $order) => [
                'code' => $order->code,
                'device_id' => $order->device_id,
                'state' => $order->state,
                'finished_at' => $order->finished_at,
            ]),
        ]);
    }

    /**
     * For whoever waits for the device. It says nothing about who that is, nor what the repair costs.
     */
    #[WithoutMiddleware('auth:sanctum')]
    #[WithoutMiddleware(RequireActive::class)]
    public function track(WorkOrder $tracked): JsonResponse
    {
        return response()->unstored([
            'state' => $tracked->state,
            'device' => $tracked->device->kind,
            'finished_at' => $tracked->finished_at,
        ]);
    }

    /**
     * Two people at once would both find it open.
     *
     * @param  Closure(WorkOrder): void  $change
     */
    private function change(WorkOrder $order, Closure $change): WorkOrderResource
    {
        return DB::transaction(function () use ($order, $change) {
            $locked = WorkOrder::query()->lockForUpdate()->findOrFail($order->id);
            Gate::authorize('update', $locked);
            $change($locked);
            $locked->save();

            return new WorkOrderResource($locked->load('technician'));
        });
    }
}
