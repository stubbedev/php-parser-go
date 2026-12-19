<?php
namespace App\Http;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;

function guards(Request $request, Request $req): void
{
    $facade = Auth::user();
    $helper = auth()->user();
    $request = $request->user();
    $admin = auth('admin')->user();
    $adminGuard = Auth::guard('admin');
    $adminUser = Auth::guard('admin')->user();
    $default = Auth::guard()->user();
    $token = auth('api');
    $unknown = auth('nope');
    $requested = $req->user('admin');
    auth()->login($admin);
    auth()->missing();
    Auth::user()->isAdmin();
}
