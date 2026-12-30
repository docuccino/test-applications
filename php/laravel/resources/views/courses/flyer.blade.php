<!DOCTYPE html>
<title>{{ $course->title }}</title>
<h1>{{ $course->title }}</h1>
@if ($course->summary !== null)
<p>{{ $course->summary }}</p>
@endif
<p>{{ $course->starts_on->toDateString() }} – {{ $course->ends_on->toDateString() }}</p>
