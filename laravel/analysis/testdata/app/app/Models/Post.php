<?php
namespace App\Models;

use App\Builders\PostBuilder;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Post extends Model
{
    public function newEloquentBuilder($query): PostBuilder
    {
        return new PostBuilder();
    }

    public function author(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }
}
