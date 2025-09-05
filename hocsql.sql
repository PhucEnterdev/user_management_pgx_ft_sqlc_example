create schema school;
-- one to one
create table if not exists users(
	user_id serial primary key,
	name varchar(50) not null,
	email varchar(100) unique not null
);
create table if not exists profiles(
	profile_id serial primary key,
	user_id int unique not null,
	phone varchar(15),
	address varchar(100),
	constraint fk_user foreign key (user_id) references users(user_id) on delete cascade 
);



--- one to many
create table if not exists categories(
	category_id serial primary key,
	name varchar(50) not null
);

create table if not exists products(
	product_id serial primary key,
	category_id int not null,
	name varchar(100) not null,
	price int not null check(price > 0),
	image varchar(255),
	constraint fk_category foreign key (category_id) references categories(category_id) on delete restrict
);

-- many to many

create table if not exists students(
	student_id serial primary key,
	name varchar(50) not null
);

create table if not exists courses(
	course_id serial primary key,
	name varchar(255) not null
);

create table if not exists student_course(
	student_id int not null,
	course_id int not null,
	primary key(student_id, course_id),
	constraint fk_student foreign key (student_id) references students(student_id) on delete cascade,
	constraint fk_course foreign key (course_id) references courses(course_id) on delete cascade
);


-- insert data to users
insert into users (name, email) values ('Phúc học Go', 'phuchocgo@gmail.com')
insert into users (name, email) values ('Phuc Enterdev', 'phuc.enterdev@gmail.com')
insert into users (name, email) values ('Phúc công sở', 'phuccongso@gmail.com')


--insert data to profiles
insert into profiles(user_id, address , phone) values (3, 'Can Tho', '0123456789');
insert into profiles(user_id, address , phone) values (2, 'Vinh Long', '0123456789');
insert into profiles(user_id, address , phone) values (1, 'Can Tho', '0123456789');


-- update users
update users set email = 'phucnguyen@gmail.com' where user_id = 1;
update profiles set phone = '07979779797979' where user_id = 2;

-- delete user
delete from users where user_id = 3;


-- select
select * from users;









