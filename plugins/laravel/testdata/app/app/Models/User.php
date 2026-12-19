<?php
namespace App\Models;

use App\Casts\Money;
use App\Enums\Status;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Database\Eloquent\Casts\AsCollection;
use Illuminate\Database\Eloquent\Casts\Attribute;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\HasOne;

/**
 * @property string $email
 */
class User extends Model implements Authenticatable
{
    use HasFactory;

    protected $casts = [
        'active' => 'boolean',
        'logins' => 'integer',
        'seen_at' => 'datetime:Y-m-d',
        'tags' => AsCollection::class,
        'secret' => 'encrypted:array',
    ];

    protected function casts(): array
    {
        return [
            'status' => Status::class,
            'balance' => Money::class,
        ];
    }

    /** @return HasMany<Post, $this> */
    public function posts(): HasMany
    {
        return $this->hasMany(Post::class);
    }

    public function profile(): HasOne
    {
        return $this->hasOne(Profile::class)->latest();
    }

    public function getDisplayNameAttribute(): string
    {
        return $this->email;
    }

    /** @return Attribute<int, never> */
    protected function age(): Attribute
    {
        return new Attribute();
    }

    public function scopeActive($query, bool $flag = true): void
    {
    }

    public function isAdmin(): bool
    {
        return false;
    }
}
