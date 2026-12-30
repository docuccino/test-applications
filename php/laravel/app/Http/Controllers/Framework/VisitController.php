<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Data\Visits\VisitData;
use App\Data\Visits\VisitOutcome;
use App\Data\Visits\VisitPlan;
use App\Enums\VisitResult;
use App\Models\Customer;
use App\Models\User;
use App\Models\Visit;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Cache;
use Spatie\LaravelData\Attributes\DataScenario;
use Spatie\LaravelData\PaginatedDataCollection;

/**
 * The visits of the technicians, for whoever plans the week.
 */
final class VisitController
{
    /**
     * What is still to come, the next one first.
     *
     * @return PaginatedDataCollection<array-key, VisitData>
     */
    public function index(): PaginatedDataCollection
    {
        $visits = Visit::query()
            ->with(['customer', 'technician'])
            ->where('ends_at', '>', now())
            ->orderBy('starts_at')
            ->orderBy('id')
            ->paginate(10)
            ->withQueryString();

        return VisitData::collect($visits, PaginatedDataCollection::class);
    }

    public function show(Visit $visit): VisitData
    {
        return VisitData::from($visit);
    }

    /**
     * The path names the customer, so one who is not there is a 404.
     */
    public function store(VisitPlan $plan, Customer $customer): VisitData
    {
        // Two plans at once would both find the technician free.
        $visit = Cache::lock("visits:{$plan->technicianId}", 10)->block(5, function () use ($plan, $customer) {
            $busy = Visit::query()
                ->where('technician_id', $plan->technicianId)
                ->where('starts_at', '<', $plan->endsAt->utc())
                ->where('ends_at', '>', $plan->startsAt->utc())
                ->exists();
            abort_if($busy, 409, 'You have another visit at that time.');

            return Visit::query()->create([
                'customer_id' => $customer->id,
                'technician_id' => $plan->technicianId,
                'place' => $plan->place->toArray(),
                'note' => $plan->note,
                'starts_at' => $plan->startsAt->utc(),
                'ends_at' => $plan->endsAt->utc(),
            ]);
        });

        return VisitData::from($visit);
    }

    /**
     * Whoever planned it can cancel it, and so can an administrator.
     */
    public function destroy(#[CurrentUser] User $user, Visit $visit): Response
    {
        self::mayChange($user, $visit);
        $visit->delete();

        return response()->noContent();
    }

    public function done(#[CurrentUser] User $user, Visit $visit, #[DataScenario(VisitResult::Done)] VisitOutcome $outcome): VisitData
    {
        return $this->close($user, $visit, VisitResult::Done, $outcome);
    }

    public function missed(#[CurrentUser] User $user, Visit $visit, #[DataScenario(VisitResult::Missed)] VisitOutcome $outcome): VisitData
    {
        return $this->close($user, $visit, VisitResult::Missed, $outcome);
    }

    private function close(User $user, Visit $visit, VisitResult $result, VisitOutcome $outcome): VisitData
    {
        self::mayChange($user, $visit);
        abort_if($visit->starts_at->isFuture(), 409, 'This visit has not begun yet.');
        $visit->forceFill(['result' => $result, 'outcome' => $outcome->toArray()])->save();

        return VisitData::from($visit);
    }

    private static function mayChange(User $user, Visit $visit): void
    {
        abort_unless($user->is_admin || $visit->technician_id === $user->id, 403, 'This is the visit of somebody else.');
    }
}
