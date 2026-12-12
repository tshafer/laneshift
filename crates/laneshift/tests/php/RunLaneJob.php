<?php
namespace Laneshift\Bridge;

// Mirror of the PHP workstream's job: a queued command addressed to a lane.
class RunLaneJob
{
    use \Illuminate\Bus\Queueable;
    public function __construct(public string $lane = 'rust', public string $handler = '', public array $args = []) {}
    public function handle(): void {}
}
