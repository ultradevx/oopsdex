{{-- Oopsdex example: A Blade page prints a variable without escaping it (XSS) --}}
{{-- --}}
{{-- Open this file in VS Code with the Oopsdex extension. The line that prints --}}
{{-- the comment body is underlined. Move the mouse over it to read why. --}}

@extends('layouts.app')

@section('content')
    <h1>{{ $post->title }}</h1>

    @foreach ($post->comments as $comment)
        <div class="comment">
            <strong>{{ $comment->author->name }}</strong>
            <p>{!! $comment->body !!}</p>
        </div>
    @endforeach

    {{ $post->comments()->paginate(20)->links() }}
@endsection
