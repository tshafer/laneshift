@extends('layout')
@section('title','Log in')
@section('content')
<h1>Log in</h1>
<form method="post" action="/login" class="card">@csrf
<div class="row"><label>Email <input name="email" type="email" value="{{ old('email','demo@example.com') }}" required></label></div>
@error('email')<div class="err">{{ $message }}</div>@enderror
<div class="row"><label>Password <input name="password" type="password" value="password" required></label></div>
<button>Log in</button></form>
@endsection
