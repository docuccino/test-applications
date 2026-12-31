<?php

declare(strict_types=1);

namespace Database\Seeders;

use App\Actions\OpenTicket;
use App\Enums\Channel;
use App\Enums\Priority;
use App\Enums\Role;
use App\Models\Article;
use App\Models\Category;
use App\Models\Comment;
use App\Models\Course;
use App\Models\Credit;
use App\Models\Customer;
use App\Models\Device;
use App\Models\Invoice;
use App\Models\Slot;
use App\Models\SparePart;
use App\Models\Storeroom;
use App\Models\Team;
use App\Models\User;
use App\Models\Visit;
use App\Models\WorkOrder;
use Illuminate\Database\Console\Seeds\WithoutModelEvents;
use Illuminate\Database\Seeder;
use Illuminate\Support\Str;

/**
 * Fills a new database with something to look at.
 *
 * Deliberate: the accounts all have the password `password`, which everybody can read here. They are for a database on
 * your own machine. A real application never seeds accounts where others can reach them.
 */
class DatabaseSeeder extends Seeder
{
    use WithoutModelEvents;

    public function run(): void
    {
        User::factory()->createMany([
            ['name' => 'Robin Field', 'email' => 'admin@example.com', 'role' => Role::Supervisor, 'is_admin' => true],
            ['name' => 'Kit Lane', 'email' => 'billing@example.com', 'role' => Role::Billing],
            ['name' => 'Noor Hill', 'email' => 'technician@example.com', 'role' => Role::Technician],
            ['name' => 'Kim Vale', 'email' => 'customer@example.com', 'role' => Role::Customer],
        ]);
        // Nobody signs in as a screen, so nobody knows this password.
        User::factory()->create(['name' => 'Service desk', 'email' => 'desk@example.com', 'role' => Role::Customer, 'is_screen' => true, 'password' => Str::random(40)]);
        $agent = User::factory()->create(['name' => 'Alex Moss', 'email' => 'agent@example.com']);

        $team = Team::query()->create(['name' => 'First line', 'slug' => 'first-line', 'settings' => []]);
        $team->members()->attach($agent);

        foreach (['Riverside Bakery', 'Hillside Books', 'Oak Street Cycles'] as $name) {
            $customer = Customer::factory()->create(['name' => $name]);
            $ticket = app(OpenTicket::class)([
                'customer_id' => $customer->id,
                'team_id' => $team->id,
                'subject' => 'The printer prints nothing',
                'body' => 'It worked until this morning.',
                'priority' => Priority::Normal,
                'channel' => Channel::Email,
            ]);
            Invoice::factory()->for($customer)->create();
            Comment::factory()->for($ticket)->for($agent, 'author')->create(['body' => 'Is the cable in?']);
        }

        Credit::factory()->create(['holder' => 'Sam Hill']);

        Article::factory()->published()->for($agent, 'author')->for(Category::factory()->state(['name' => 'Networks']))->create([
            'slug' => 'restart-your-router',
            'title' => 'Restart your router',
            'body' => 'Pull the plug, count to ten, and put it back.',
        ]);

        $storeroom = Storeroom::factory()->create();
        $router = Device::factory()->create(['name' => 'Front desk router', 'in_service' => true, 'storeroom_id' => $storeroom->id]);
        Device::factory()->create(['name' => 'Spare router', 'storeroom_id' => $storeroom->id]);
        $course = Course::factory()->hasAttached($router, ['position' => 10])->create(['slug' => 'first-router', 'title' => 'Your First Router']);
        Slot::factory()->for($course)->count(3)->create();
        Visit::query()->create([
            'customer_id' => Customer::query()->firstOrFail()->id,
            'technician_id' => User::query()->where('role', Role::Technician)->firstOrFail()->id,
            'place' => ['type' => 'on_site', 'room' => 'The bakery, behind the ovens', 'needs_badge' => false],
            'starts_at' => today()->addDays(2)->setTime(9, 0),
            'ends_at' => today()->addDays(2)->setTime(10, 30),
        ]);

        $supply = new SparePart(['number' => 'PSU-12V', 'name' => 'Power supply, 12 V', 'price' => '24.95', 'purchase_price' => '11.20', 'ordered_from' => 'orders@example.com']);
        $supply->forceFill(['stock' => 3])->save();

        $order = new WorkOrder(['way' => 'in_house', 'price_limit' => 15000, 'contact' => ['email' => 'customer@example.com'], 'accessories' => ['charger']]);
        $order->device()->associate($router)->forceFill(['code' => 'DEMQ7K2WX9PA'])->save();
    }
}
