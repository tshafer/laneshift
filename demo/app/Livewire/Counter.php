<?php

namespace App\Livewire;

use Livewire\Component;

/** Real Livewire v3 component: server-side state, so every click is a POST /livewire/update that only PHP can answer. */
class Counter extends Component
{
    public int $count = 0;

    public function increment(): void
    {
        $this->count++;
    }

    public function render()
    {
        return view('livewire.counter');
    }
}
