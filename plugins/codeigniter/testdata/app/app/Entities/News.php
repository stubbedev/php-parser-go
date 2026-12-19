<?php

namespace App\Entities;

use CodeIgniter\Entity\Entity;

class News extends Entity
{
    protected $datamap = [
        'headline' => 'title',
    ];

    protected $casts = [
        'tags' => 'csv',
        'score' => '?float',
        'meta' => 'json-array',
        'link' => 'uri',
    ];

    public function getSlug(): string
    {
        return '';
    }
}
