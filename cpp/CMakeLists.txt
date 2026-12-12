cmake_minimum_required(VERSION 3.16)
project(lr4_variant15 LANGUAGES CXX)
set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)
find_package(Threads REQUIRED)
# Собираем один исполняемый файл из точки входа и трёх модулей проекта:
# генератор данных, алгоритмы обработки и демонстрация синхронизации.
add_executable(lr4_cpp
    src/main.cpp
    src/generator.cpp
    src/processor.cpp
    src/sync_bench.cpp
    src/banker.cpp
)
# Заголовки модулей находятся в каталоге include/.
target_include_directories(lr4_cpp PRIVATE include)
# Подключаем системную библиотеку потоков.
target_link_libraries(lr4_cpp PRIVATE Threads::Threads)
if(MSVC)
  target_compile_options(lr4_cpp PRIVATE /W4 /O2)
else()
  target_compile_options(lr4_cpp PRIVATE -Wall -Wextra -Wpedantic -O2)
endif()
