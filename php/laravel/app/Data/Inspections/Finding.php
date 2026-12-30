<?php

declare(strict_types=1);

namespace App\Data\Inspections;

use Illuminate\Validation\Rule;
use Spatie\LaravelData\Data;
use Spatie\LaravelData\Support\Validation\ValidationContext;

/**
 * One thing that is wrong with a device. The worst need a note and a photograph.
 */
final class Finding extends Data
{
    /**
     * @param  list<int>  $position  where on the photograph, from the left and from the top
     * @param  list<string>  $actions
     */
    public function __construct(
        public string $area,
        public int $severity,
        public ?string $note = null,
        public array $position = [0, 0],
        public array $actions = [],
        public ?Repair $repair = null,
    ) {}

    /**
     * @return array<string, list<mixed>>
     */
    public static function rules(ValidationContext $context): array
    {
        $sent = data_get($context->payload, 'severity');
        $severity = is_numeric($sent) ? (int) $sent : null;

        return [
            'area' => ['required', 'string', Rule::in(['case', 'screen', 'power'])],
            'severity' => ['required', 'integer', 'between:1,3'],
            'note' => $severity === 3 ? ['required', 'string', 'min:10', 'max:1000'] : ['nullable', 'string', 'max:1000'],
            'position' => ['nullable', 'list', 'size:2'],
            'position.*' => ['integer', 'min:0'],
            'actions' => ['nullable', 'list', 'doesnt_contain:discard', ...$severity === 3 ? ['contains:photograph'] : []],
            'actions.*' => ['string', Rule::in(['photograph', 'clean', 'isolate']), 'distinct'],
            'repair' => [$severity === 1 ? 'prohibited' : 'nullable', 'array'],
        ];
    }

    /**
     * What is kept with the inspection.
     *
     * @return array<string, mixed>
     */
    public function toKeep(): array
    {
        return [
            'area' => $this->area,
            'severity' => $this->severity,
            ...$this->note === null ? [] : ['note' => $this->note],
            'position' => $this->position,
            'actions' => $this->actions,
        ];
    }
}
