create database if not exists ginblog;

use ginblog;

create table if not exists users (
    id int auto_increment primary key,
    username varchar(50) not null unique,
    password varchar(255) not null,
    email varchar(100) not null unique,
    created_at datetime default current_timestamp,
    updated_at datetime default current_timestamp on update current_timestamp,
    deleted_at datetime default null
);

create table if not exists posts (
    id int auto_increment primary key,
    user_id int not null,
    title varchar(255) not null,
    content text not null,
    visibility enum('public', 'private') default 'public',
    created_at datetime default current_timestamp,
    updated_at datetime default current_timestamp on update current_timestamp,
    deleted_at datetime default null,
    foreign key (user_id) references users(id)
);

insert into users (username, password, email) values
('admin', '123456', 'admin@gmail.com');

insert into posts (user_id, title, content, visibility) values
(1, 'Welcome to GinBlog', 'This is the first post on GinBlog. Enjoy your stay!', 'public'),
(1, 'Getting Started', 'Here are some tips to get started with GinBlog.', 'public');


