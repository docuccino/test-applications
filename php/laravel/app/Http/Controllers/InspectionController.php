<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Data\Inspections\Finding;
use App\Data\Inspections\InspectionReport;
use App\Http\Resources\InspectionResource;
use App\Models\Device;

final class InspectionController
{
    /**
     * Keep the report of an inspection.
     */
    public function store(InspectionReport $report, Device $device): InspectionResource
    {
        return new InspectionResource($device->inspections()->create([
            'inspector' => $report->inspector,
            'inspected_at' => $report->inspected_at,
            'grade' => $report->grade,
            'findings' => array_map(fn (Finding $finding) => $finding->toKeep(), $report->findings),
        ]));
    }
}
